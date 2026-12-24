package service

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"teachain/internal/chain"
	"teachain/internal/db"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func setupTest(t *testing.T) *Service {
	t.Helper()
	dir := t.TempDir()
	database, err := gorm.Open(sqlite.Open(filepath.Join(dir, "test.db")), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if sqlDB, err := database.DB(); err == nil {
			sqlDB.Close()
		}
	})
	if err := database.AutoMigrate(db.AutoMigrateTables()...); err != nil {
		t.Fatal(err)
	}
	ledger, err := chain.New(filepath.Join(dir, "chain.json"))
	if err != nil {
		t.Fatal(err)
	}
	svc := New(database, ledger)
	admin := db.User{Username: "admin", Password: HashPassword("123456"), Role: "admin", AuditStatus: 1}
	farmer := db.User{Username: "farmer", Password: HashPassword("123456"), Role: "farmer", AuditStatus: 1}
	processor := db.User{Username: "processor", Password: HashPassword("123456"), Role: "processor", AuditStatus: 1}
	logistics := db.User{Username: "logistics", Password: HashPassword("123456"), Role: "logistics", AuditStatus: 1}
	for _, u := range []*db.User{&admin, &farmer, &processor, &logistics} {
		if err := database.Create(u).Error; err != nil {
			t.Fatal(err)
		}
	}
	return svc
}

// 用例①：茶园审核与编码生成测试
func TestCase1_LandAuditAndCode(t *testing.T) {
	s := setupTest(t)
	var farmer db.User
	s.DB.Where("username = ?", "farmer").First(&farmer)
	var admin db.User
	s.DB.Where("username = ?", "admin").First(&admin)

	land, err := s.SubmitLandInfo(farmer.ID, db.TeaLand{OriginVillage: "信阳市浉河区车云山村", LandArea: 12.5, Altitude: 620})
	if err != nil || !strings.HasPrefix(land.LandCode, "XY-LAND-") || land.AuditStatus != 0 {
		t.Fatalf("提交地块失败: %+v %v", land, err)
	}
	audited, err := s.AuditLandInfo(land.ID, 1, "")
	if err != nil || !audited.IsLock || audited.AuditStatus != 1 {
		t.Fatalf("审核通过并锁定失败: %+v %v", audited, err)
	}
	if _, err := s.AuditLandInfo(land.ID, 2, ""); err == nil {
		t.Fatal("已锁定地块不应允许重复审核")
	}
	_ = admin
}

// 用例②：全环节数据录入完整性测试 + 角色权限校验
func TestCase2_FullStageEntry(t *testing.T) {
	s := setupTest(t)
	var farmer, processor, logistics db.User
	s.DB.Where("username = ?", "farmer").First(&farmer)
	s.DB.Where("username = ?", "processor").First(&processor)
	s.DB.Where("username = ?", "logistics").First(&logistics)

	land, _ := s.SubmitLandInfo(farmer.ID, db.TeaLand{OriginVillage: "信阳市浉河区车云山村", LandArea: 10})
	s.AuditLandInfo(land.ID, 1, "")
	batch, err := s.CreateBatch(farmer.ID, land.ID, "2026-04-18 08:30", "明前特级信阳毛尖", 36)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SaveTraceData("plant", batch.ID, &farmer, map[string]interface{}{"fertilize_record": "有机肥", "pick_person": "张茶农"}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveTraceData("plant", batch.ID, &processor, map[string]interface{}{}); err == nil {
		t.Fatal("加工商户不应可录入种植数据")
	}
	if err := s.SaveTraceData("process", batch.ID, &processor, map[string]interface{}{"fry_craft": "手工炒制"}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveTraceData("logistics", batch.ID, &logistics, map[string]interface{}{"vehicle": "豫S·T8866"}); err != nil {
		t.Fatal(err)
	}
	var p db.TeaPlant
	var pr db.TeaProcess
	var lg db.TeaLogistics
	if s.DB.Where("batch_id = ?", batch.ID).First(&p).Error != nil ||
		s.DB.Where("batch_id = ?", batch.ID).First(&pr).Error != nil ||
		s.DB.Where("batch_id = ?", batch.ID).First(&lg).Error != nil {
		t.Fatal("三张环节表数据不完整")
	}
}

// 用例③：上链存证与重复上链拦截测试
func TestCase3_UploadAndDuplicateBlock(t *testing.T) {
	s := setupTest(t)
	bid := prepareUploadedBatch(t, s)
	rec, err := s.UploadHashToChain(bid, "admin")
	if err == nil || !strings.Contains(err.Error(), "该批次已上链") {
		t.Fatalf("重复上链应被拦截, got %v %+v", err, rec)
	}
	ok, issues := s.Chain.VerifyChain()
	if !ok {
		t.Fatalf("链完整性异常: %v", issues)
	}
}

// 用例④：扫码核验与哈希比对测试
func TestCase4_QRVerify(t *testing.T) {
	s := setupTest(t)
	bid := prepareUploadedBatch(t, s)
	var b db.TeaBatch
	s.DB.Where("batch_id = ?", bid).First(&b)
	got, err := s.FindBatchByToken(b.QRToken)
	if err != nil || got != bid {
		t.Fatalf("二维码令牌解析失败: %s %v", got, err)
	}
	res, err := s.VerifyBatch(bid, "http://127.0.0.1:8080")
	if err != nil || !res.Verified || res.Tampered || res.LocalHash != res.ChainHash {
		t.Fatalf("核验应通过: %+v %v", res, err)
	}
}

// 用例⑤：模拟数据篡改预警测试
func TestCase5_TamperAlert(t *testing.T) {
	s := setupTest(t)
	bid := prepareUploadedBatch(t, s)
	if err := s.SimulateTamper(bid, "origin_village", "外地冒充产区"); err != nil {
		t.Fatal(err)
	}
	res, err := s.VerifyBatch(bid, "")
	if err != nil || res.Verified || !res.Tampered || !strings.Contains(res.Message, "篡改") {
		t.Fatalf("篡改应触发预警: %+v %v", res, err)
	}
	if res.LocalHash == res.ChainHash {
		t.Fatal("篡改后本地哈希应与链上哈希不同")
	}
}

func prepareUploadedBatch(t *testing.T, s *Service) string {
	t.Helper()
	var farmer db.User
	s.DB.Where("username = ?", "farmer").First(&farmer)
	land, err := s.SubmitLandInfo(farmer.ID, db.TeaLand{OriginVillage: "信阳市浉河区车云山村", LandArea: 10, Altitude: 600})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.AuditLandInfo(land.ID, 1, ""); err != nil {
		t.Fatal(err)
	}
	b, err := s.CreateBatch(farmer.ID, land.ID, "2026-04-18 08:30", "明前特级信阳毛尖", 30)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SaveTraceData("plant", b.ID, &farmer, map[string]interface{}{"fertilize_record": "有机肥", "pick_person": "张茶农"}); err != nil {
		t.Fatal(err)
	}
	_ = time.Now()
	if _, err := s.UploadHashToChain(b.ID, "admin"); err != nil {
		t.Fatal(err)
	}
	return b.ID
}

// 用例⑥：自助注册（含消费者）、集体审核与管理员只读
func TestCase6_SelfRegisterAndCollectiveAudit(t *testing.T) {
	s := setupTest(t)
	consumer, err := s.Register("consumer_new", "123456", "consumer", "信阳市", "13800000009")
	if err != nil || consumer.Role != "consumer" || consumer.AuditStatus != 1 {
		t.Fatalf("消费者自助注册失败: %+v %v", consumer, err)
	}
	if _, err := s.Register("hacker_admin", "123456", "admin", "", ""); err == nil {
		t.Fatal("不允许自助注册管理员")
	}
	bid := prepareUploadedBatch(t, s)
	if _, err := s.SubmitAudit(bid, "consumer_new", "consumer", "pass", "溯源信息完整"); err != nil {
		t.Fatal(err)
	}
	if len(s.ListAudits(bid)) != 1 {
		t.Fatal("审核记录未保存")
	}
	var admin db.User
	s.DB.Where("username = ?", "admin").First(&admin)
	if err := s.SaveTraceData("plant", bid, &admin, map[string]interface{}{"fertilize_record": "管理员试图修改"}); err == nil {
		t.Fatal("管理员不应有权修改业务数据")
	}
}
