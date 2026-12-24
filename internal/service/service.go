package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"teachain/internal/chain"
	"teachain/internal/db"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Service struct {
	DB    *gorm.DB
	Chain *chain.Ledger
}

func New(database *gorm.DB, ledger *chain.Ledger) *Service {
	return &Service{DB: database, Chain: ledger}
}

func HashPassword(pwd string) string {
	sum := sha256.Sum256([]byte("teatrace-salt:" + pwd))
	return hex.EncodeToString(sum[:])
}

func SHA256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// ---------------- 用户与权限 ----------------

func (s *Service) Login(username, password string) (*db.User, error) {
	var u db.User
	if err := s.DB.Where("username = ?", username).First(&u).Error; err != nil {
		return nil, errors.New("账号或密码错误")
	}
	if u.Password != HashPassword(password) {
		return nil, errors.New("账号或密码错误")
	}
	if u.AuditStatus == 2 {
		return nil, errors.New("账号已被驳回，请联系管理员")
	}
	return &u, nil
}

func (s *Service) Register(username, password, role, region, contact string) (*db.User, error) {
	if strings.TrimSpace(username) == "" || strings.TrimSpace(password) == "" {
		return nil, errors.New("账号和密码不能为空")
	}
	if role != "farmer" && role != "processor" && role != "logistics" && role != "consumer" {
		return nil, errors.New("角色不合法，仅支持茶农/加工商户/物流人员/消费者；管理员不可自助注册")
	}
	if len([]rune(username)) < 2 || len([]rune(username)) > 32 {
		return nil, errors.New("账号长度需为 2-32 个字符")
	}
	if len(password) < 6 {
		return nil, errors.New("密码长度不少于 6 位")
	}
	var count int64
	s.DB.Model(&db.User{}).Where("username = ?", username).Count(&count)
	if count > 0 {
		return nil, errors.New("账号已存在")
	}
	u := db.User{
		Username: username, Password: HashPassword(password), Role: role,
		Region: region, Contact: contact, AuditStatus: 1,
	}
	if err := s.DB.Create(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func RoleAllowed(role string, allowed ...string) bool {
	for _, a := range allowed {
		if role == a {
			return true
		}
	}
	return false
}

// GenerateLandCode 生成唯一茶园地块编码（论文 6.1.2）
func GenerateLandCode(userID uint, now time.Time) string {
	// 精确到秒 + 随机后缀，避免同一用户同一分钟内提交多个地块时编码冲突
	return fmt.Sprintf("XY-LAND-%s-%d-%s", now.Format("20060102150405"), userID, strings.ToUpper(uuid.NewString()[:4]))
}

func (s *Service) SubmitLandInfo(userID uint, req db.TeaLand) (*db.TeaLand, error) {
	if strings.TrimSpace(req.OriginVillage) == "" || req.LandArea <= 0 {
		return nil, errors.New("地块信息不完整，请完善产地与面积")
	}
	req.ID = 0
	req.UserID = userID
	req.LandCode = GenerateLandCode(userID, time.Now())
	req.AuditStatus = 0
	req.IsLock = false
	if err := s.DB.Create(&req).Error; err != nil {
		return nil, err
	}
	return &req, nil
}

func (s *Service) AuditLandInfo(landID uint, status int, reason string) (*db.TeaLand, error) {
	return s.AuditLandInfoBy(landID, status, reason, "用户")
}

// AuditLandInfoBy 所有用户与消费者均可审核茶园资质，记录审核人
func (s *Service) AuditLandInfoBy(landID uint, status int, reason, auditor string) (*db.TeaLand, error) {
	if status != 1 && status != 2 {
		return nil, errors.New("审核状态不合法")
	}
	var land db.TeaLand
	if err := s.DB.First(&land, landID).Error; err != nil {
		return nil, errors.New("地块不存在")
	}
	if land.IsLock {
		return nil, errors.New("地块已锁定，不可重复审核")
	}
	land.AuditStatus = status
	land.RejectReason = reason
	land.Auditor = strings.TrimSpace(auditor)
	if status == 1 {
		land.IsLock = true // 审核通过后锁定核心产地信息，禁止任何人修改
	}
	if err := s.DB.Save(&land).Error; err != nil {
		return nil, err
	}
	return &land, nil
}

// SubmitAudit 任意用户或消费者提交溯源审核意见（不改变业务原始数据）
func (s *Service) SubmitAudit(batchID, reviewer, role, result, opinion string) (*db.TeaAudit, error) {
	if _, err := s.GetBatch(batchID); err != nil {
		return nil, err
	}
	if result != "pass" && result != "doubt" {
		return nil, errors.New("审核结论不合法")
	}
	reviewer = strings.TrimSpace(reviewer)
	if reviewer == "" {
		return nil, errors.New("请填写审核人")
	}
	item := db.TeaAudit{
		BatchID: batchID, Reviewer: reviewer, Role: role,
		Result: result, Opinion: strings.TrimSpace(opinion),
	}
	if err := s.DB.Create(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *Service) ListAudits(batchID string) []db.TeaAudit {
	var list []db.TeaAudit
	q := s.DB.Order("id desc").Limit(100)
	if batchID != "" {
		q = q.Where("batch_id = ?", batchID)
	}
	q.Find(&list)
	return list
}

// ---------------- 批次与全流程溯源录入 ----------------

func (s *Service) CreateBatch(userID uint, landID uint, pickTime, category string, estYield float64) (*db.TeaBatch, error) {
	var land db.TeaLand
	if err := s.DB.First(&land, landID).Error; err != nil {
		return nil, errors.New("茶园地块不存在")
	}
	if land.UserID != userID {
		return nil, errors.New("无权使用该茶园地块")
	}
	if land.AuditStatus != 1 || !land.IsLock {
		return nil, errors.New("茶园资质未审核通过，不能创建批次")
	}
	batch := db.TeaBatch{
		ID:          fmt.Sprintf("XY-BATCH-%s-%s", time.Now().Format("20060102"), strings.ToUpper(uuid.NewString()[:6])),
		LandID:      landID,
		PickTime:    pickTime,
		TeaCategory: category,
		EstYield:    estYield,
		BatchStatus: "created",
		QRToken:     uuid.NewString(),
	}
	if err := s.DB.Create(&batch).Error; err != nil {
		return nil, err
	}
	return &batch, nil
}

func (s *Service) GetBatch(batchID string) (*db.TeaBatch, error) {
	var b db.TeaBatch
	if err := s.DB.Where("batch_id = ?", batchID).First(&b).Error; err != nil {
		return nil, errors.New("对应茶叶批次不存在")
	}
	return &b, nil
}

func (s *Service) SaveTraceData(stage, batchID string, user *db.User, payload map[string]interface{}) error {
	if _, err := s.GetBatch(batchID); err != nil {
		return err
	}
	switch stage {
	case "plant":
		if !RoleAllowed(user.Role, "farmer") {
			return errors.New("仅茶农可录入种植农事数据，管理员无权修改业务数据")
		}
		item := db.TeaPlant{
			BatchID:      batchID,
			FertilizeRec: str(payload, "fertilize_record"),
			WeedRecord:   str(payload, "weed_record"),
			PestRecord:   str(payload, "pest_record"),
			PickPerson:   str(payload, "pick_person"),
			EntryTime:    time.Now(),
		}
		var old db.TeaPlant
		if s.DB.Where("batch_id = ?", batchID).First(&old).Error == nil {
			item.ID = old.ID
		}
		return s.DB.Save(&item).Error

	case "process":
		if !RoleAllowed(user.Role, "processor") {
			return errors.New("仅加工商户可录入加工数据，管理员无权修改业务数据")
		}
		item := db.TeaProcess{
			BatchID:       batchID,
			ProcessTime:   str(payload, "process_time"),
			FryCraft:      str(payload, "fry_craft"),
			Equipment:     str(payload, "equipment"),
			ProcessPerson: str(payload, "process_person"),
			Remark:        str(payload, "remark"),
			EntryTime:     time.Now(),
		}
		var old db.TeaProcess
		if s.DB.Where("batch_id = ?", batchID).First(&old).Error == nil {
			item.ID = old.ID
		}
		return s.DB.Save(&item).Error

	case "logistics":
		if !RoleAllowed(user.Role, "logistics") {
			return errors.New("仅物流人员可录入仓储物流与销售数据，管理员无权修改业务数据")
		}
		item := db.TeaLogistics{
			BatchID:         batchID,
			InTime:          str(payload, "in_time"),
			StorageTemp:     str(payload, "storage_temp"),
			StorageHumidity: str(payload, "storage_humidity"),
			Vehicle:         str(payload, "vehicle"),
			TransferNode:    str(payload, "transfer_node"),
			CirculateTime:   str(payload, "circulate_time"),
			DealerInfo:      str(payload, "dealer_info"),
			StoreName:       str(payload, "store_name"),
			SaleTime:        str(payload, "sale_time"),
			EntryTime:       time.Now(),
		}
		var old db.TeaLogistics
		if s.DB.Where("batch_id = ?", batchID).First(&old).Error == nil {
			item.ID = old.ID
		}
		return s.DB.Save(&item).Error

	default:
		return errors.New("未知的溯源环节")
	}
}

func str(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok && v != nil {
		return fmt.Sprintf("%v", v)
	}
	return ""
}

// ---------------- 哈希指纹与上链存证 ----------------

// canonicalData 按固定字段顺序汇总单批次全链路数据，保证哈希可复现
func (s *Service) canonicalData(batchID string) (map[string]interface{}, error) {
	batch, err := s.GetBatch(batchID)
	if err != nil {
		return nil, err
	}
	var land db.TeaLand
	if err := s.DB.First(&land, batch.LandID).Error; err != nil {
		return nil, errors.New("关联茶园地块不存在")
	}
	var plant db.TeaPlant
	s.DB.Where("batch_id = ?", batchID).First(&plant)
	var process db.TeaProcess
	s.DB.Where("batch_id = ?", batchID).First(&process)
	var logistics db.TeaLogistics
	s.DB.Where("batch_id = ?", batchID).First(&logistics)

	return map[string]interface{}{
		"batch_id":       batch.ID,
		"land_code":      land.LandCode,
		"origin_village": land.OriginVillage,
		"altitude":       land.Altitude,
		"land_area":      land.LandArea,
		"tea_variety":    land.TeaVariety,
		"pick_time":      batch.PickTime,
		"tea_category":   batch.TeaCategory,
		"est_yield":      batch.EstYield,
		"plant":          []string{plant.FertilizeRec, plant.WeedRecord, plant.PestRecord, plant.PickPerson},
		"process":        []string{process.ProcessTime, process.FryCraft, process.Equipment, process.ProcessPerson, process.Remark},
		"logistics":      []string{logistics.InTime, logistics.StorageTemp, logistics.StorageHumidity, logistics.Vehicle, logistics.TransferNode, logistics.CirculateTime, logistics.DealerInfo, logistics.StoreName, logistics.SaleTime},
	}, nil
}

func ComputeDataHash(data map[string]interface{}) (string, error) {
	// 用 sorted keys 保证 map 序列化稳定
	var sortedKeys []string
	for k := range data {
		sortedKeys = append(sortedKeys, k)
	}
	sort.Strings(sortedKeys)
	ordered := make([][]interface{}, 0, len(sortedKeys))
	for _, k := range sortedKeys {
		ordered = append(ordered, []interface{}{k, data[k]})
	}
	raw, err := json.Marshal(ordered)
	if err != nil {
		return "", err
	}
	return SHA256Hex(string(raw)), nil
}

// UploadHashToChain SHA-256 计算数字指纹并调用智能合约上链
func (s *Service) UploadHashToChain(batchID, operator string) (*db.TeaChain, error) {
	data, err := s.canonicalData(batchID)
	if err != nil {
		return nil, err
	}
	hashData, err := ComputeDataHash(data)
	if err != nil {
		return nil, err
	}
	txHash, blockTime, err := s.Chain.SaveHash(batchID, hashData, operator)
	if err != nil {
		return nil, err
	}
	record := db.TeaChain{
		BatchID:      batchID,
		DataHash:     hashData,
		BlockTime:    blockTime,
		ContractAddr: chain.ContractAddress,
		TxHash:       txHash,
		ChainStatus:  "success",
	}
	if err := s.DB.Create(&record).Error; err != nil {
		return nil, err
	}
	s.DB.Model(&db.TeaBatch{}).Where("batch_id = ?", batchID).Update("batch_status", "uploaded")
	return &record, nil
}

// ---------------- 溯源查询与真伪核验 ----------------

type TraceResult struct {
	Batch        db.TeaBatch            `json:"batch"`
	Land         db.TeaLand             `json:"land"`
	Plant        db.TeaPlant            `json:"plant"`
	Process      db.TeaProcess          `json:"process"`
	Logistics    db.TeaLogistics        `json:"logistics"`
	ChainRecord  *db.TeaChain           `json:"chain_record"`
	LocalHash    string                 `json:"local_hash"`
	ChainHash    string                 `json:"chain_hash"`
	Verified     bool                   `json:"verified"`
	Tampered     bool                   `json:"tampered"`
	Message      string                 `json:"message"`
	ChainHealthy bool                   `json:"chain_healthy"`
	QRURL        string                 `json:"qr_url"`
}

func (s *Service) VerifyBatch(batchID, baseURL string) (*TraceResult, error) {
	data, err := s.canonicalData(batchID)
	if err != nil {
		return nil, err
	}
	localHash, err := ComputeDataHash(data)
	if err != nil {
		return nil, err
	}
	chainHash, blockTime, ok := s.Chain.GetHash(batchID)
	healthy, _ := s.Chain.VerifyChain()

	var batch db.TeaBatch
	if err := s.DB.Where("batch_id = ?", batchID).First(&batch).Error; err != nil {
		return nil, err
	}
	var land db.TeaLand
	s.DB.First(&land, batch.LandID)

	res := &TraceResult{
		Batch:        batch,
		Land:         land,
		LocalHash:    localHash,
		ChainHash:    chainHash,
		ChainHealthy: healthy,
	}
	s.DB.Where("batch_id = ?", batchID).First(&res.Plant)
	s.DB.Where("batch_id = ?", batchID).First(&res.Process)
	s.DB.Where("batch_id = ?", batchID).First(&res.Logistics)
	var cr db.TeaChain
	if s.DB.Where("batch_id = ?", batchID).First(&cr).Error == nil {
		res.ChainRecord = &cr
	}
	if ok {
		res.ChainRecord = &db.TeaChain{
			BatchID: batchID, DataHash: chainHash, BlockTime: blockTime,
			ContractAddr: chain.ContractAddress, ChainStatus: "success",
		}
	}
	res.QRURL = strings.TrimRight(baseURL, "/") + "/trace/" + res.Batch.QRToken

	if !ok {
		res.Message = "该批次尚未上链存证，溯源信息不可信"
		res.Tampered = true
	} else if localHash != chainHash || !healthy {
		res.Message = "数据异常，存在篡改伪造风险"
		res.Tampered = true
	} else {
		res.Verified = true
		res.Message = "数据真实有效，未被篡改"
	}
	return res, nil
}

// FindBatchByToken 通过二维码令牌查询批次 ID
func (s *Service) FindBatchByToken(token string) (string, error) {
	var b db.TeaBatch
	if err := s.DB.Where("qr_token = ?", token).First(&b).Error; err != nil {
		return "", errors.New("无效的溯源二维码")
	}
	return b.ID, nil
}

// SimulateTamper 教学演示：模拟后台数据库被篡改，用于验证防篡改预警
func (s *Service) SimulateTamper(batchID, field, newValue string) error {
	var land db.TeaLand
	var batch db.TeaBatch
	if err := s.DB.Where("batch_id = ?", batchID).First(&batch).Error; err != nil {
		return err
	}
	switch field {
	case "origin_village":
		if err := s.DB.First(&land, batch.LandID).Error; err != nil {
			return err
		}
		return s.DB.Model(&land).Update("origin_village", newValue).Error
	case "tea_category":
		return s.DB.Model(&batch).Update("tea_category", newValue).Error
	case "fry_craft":
		return s.DB.Model(&db.TeaProcess{}).Where("batch_id = ?", batchID).Update("fry_craft", newValue).Error
	default:
		return errors.New("仅支持 origin_village / tea_category / fry_craft 字段的篡改演示")
	}
}

// RestoreField 教学演示：按原始值恢复被模拟篡改的字段
func (s *Service) RestoreField(batchID, field, originValue string) error {
	return s.SimulateTamper(batchID, field, originValue)
}

// GetStages 返回批次三环节已录入数据，供前端预填与进度展示
func (s *Service) GetStages(batchID string) (map[string]interface{}, error) {
	if _, err := s.GetBatch(batchID); err != nil {
		return nil, err
	}
	var plant db.TeaPlant
	var process db.TeaProcess
	var logistics db.TeaLogistics
	hasPlant := s.DB.Where("batch_id = ?", batchID).First(&plant).Error == nil
	hasProcess := s.DB.Where("batch_id = ?", batchID).First(&process).Error == nil
	hasLogistics := s.DB.Where("batch_id = ?", batchID).First(&logistics).Error == nil
	return map[string]interface{}{
		"plant": hasPlant, "process": hasProcess, "logistics": hasLogistics,
		"plant_data": plant, "process_data": process, "logistics_data": logistics,
		"completed": map[string]bool{"plant": hasPlant, "process": hasProcess, "logistics": hasLogistics},
	}, nil
}

func (s *Service) ListUsers() []db.User {
	var users []db.User
	s.DB.Order("id asc").Find(&users)
	return users
}

// ---------------- 统计与后台管理 ----------------

func (s *Service) Stats() map[string]interface{} {
	var users, lands, pendingLands, batches, uploaded, chainRecords int64
	s.DB.Model(&db.User{}).Count(&users)
	s.DB.Model(&db.TeaLand{}).Count(&lands)
	s.DB.Model(&db.TeaLand{}).Where("audit_status = 0").Count(&pendingLands)
	s.DB.Model(&db.TeaBatch{}).Count(&batches)
	s.DB.Model(&db.TeaBatch{}).Where("batch_status = 'uploaded'").Count(&uploaded)
	s.DB.Model(&db.TeaChain{}).Count(&chainRecords)

	anomalies := []string{}
	var allBatches []db.TeaBatch
	s.DB.Find(&allBatches)
	for _, b := range allBatches {
		res, err := s.VerifyBatch(b.ID, "")
		if err == nil && res.ChainHash != "" && res.Tampered {
			anomalies = append(anomalies, b.ID)
		}
	}
	return map[string]interface{}{
		"users": users, "lands": lands, "pending_lands": pendingLands,
		"batches": batches, "uploaded": uploaded, "chain_records": chainRecords,
		"anomalies": anomalies,
	}
}
