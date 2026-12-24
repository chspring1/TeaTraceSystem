package db

import "time"

// 论文 5.2 数据结构设计：共 7 张核心数据表

// User 用户信息表（user）
type User struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Username    string    `gorm:"size:64;uniqueIndex;not null" json:"username"`
	Password    string    `gorm:"size:128;not null" json:"-"`
	Role        string    `gorm:"size:20;not null" json:"role"` // farmer / processor / logistics / consumer / admin
	Region      string    `gorm:"size:128" json:"region"`
	Contact     string    `gorm:"size:64" json:"contact"`
	AuditStatus int       `gorm:"default:1" json:"audit_status"` // 0 待审核 1 已通过 2 已驳回
	CreatedAt   time.Time `json:"created_at"`
}

// TeaLand 茶园地块信息表（tea_land）
type TeaLand struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	LandCode     string    `gorm:"size:64;uniqueIndex;not null" json:"land_code"`
	UserID       uint      `gorm:"index;not null" json:"user_id"`
	OriginVillage string   `gorm:"size:128;not null" json:"origin_village"`
	Altitude     float64   `json:"altitude"`
	LandArea     float64   `json:"land_area"`
	TeaVariety   string    `gorm:"size:64" json:"tea_variety"`
	CertFile     string    `gorm:"size:255" json:"cert_file"`
	AuditStatus  int       `gorm:"default:0" json:"audit_status"` // 0 待审核 1 通过 2 驳回
	IsLock       bool      `gorm:"default:false" json:"is_lock"`
	RejectReason string    `gorm:"size:255" json:"reject_reason,omitempty"`
	Auditor      string    `gorm:"size:64" json:"auditor,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

// TeaBatch 茶叶批次表（tea_batch）
type TeaBatch struct {
	ID          string    `gorm:"column:batch_id;primaryKey;size:64" json:"batch_id"`
	LandID      uint      `gorm:"index;not null" json:"land_id"`
	PickTime    string    `gorm:"size:32" json:"pick_time"`
	TeaCategory string    `gorm:"size:64" json:"tea_category"`
	EstYield    float64   `json:"est_yield"`
	BatchStatus string    `gorm:"size:20;default:'created'" json:"batch_status"`
	QRToken     string    `gorm:"size:64;uniqueIndex" json:"qr_token"`
	CreatedAt   time.Time `json:"created_at"`
}

// TeaPlant 种植溯源表（tea_plant）
type TeaPlant struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BatchID       string    `gorm:"size:64;index;not null" json:"batch_id"`
	FertilizeRec  string    `gorm:"column:fertilize_record;type:text" json:"fertilize_record"`
	WeedRecord    string    `gorm:"type:text" json:"weed_record"`
	PestRecord    string    `gorm:"type:text" json:"pest_record"`
	PickPerson    string    `gorm:"size:64" json:"pick_person"`
	EntryTime     time.Time `json:"entry_time"`
}

// TeaProcess 加工溯源表（tea_process）
type TeaProcess struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BatchID      string    `gorm:"size:64;index;not null" json:"batch_id"`
	ProcessTime  string    `gorm:"size:32" json:"process_time"`
	FryCraft     string    `gorm:"size:128" json:"fry_craft"`
	Equipment    string    `gorm:"size:128" json:"equipment"`
	ProcessPerson string   `gorm:"size:64" json:"process_person"`
	Remark       string    `gorm:"type:text" json:"remark"`
	EntryTime    time.Time `json:"entry_time"`
}

// TeaLogistics 仓储物流表（tea_logistics，含终端销售信息）
type TeaLogistics struct {
	ID            uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BatchID       string    `gorm:"size:64;index;not null" json:"batch_id"`
	InTime        string    `gorm:"size:32" json:"in_time"`
	StorageTemp   string    `gorm:"size:32" json:"storage_temp"`
	StorageHumidity string  `gorm:"size:32" json:"storage_humidity"`
	Vehicle       string    `gorm:"size:64" json:"vehicle"`
	TransferNode  string    `gorm:"size:128" json:"transfer_node"`
	CirculateTime string    `gorm:"size:32" json:"circulate_time"`
	DealerInfo    string    `gorm:"size:128" json:"dealer_info"`
	StoreName     string    `gorm:"size:128" json:"store_name"`
	SaleTime      string    `gorm:"size:32" json:"sale_time"`
	EntryTime     time.Time `json:"entry_time"`
}

// TeaChain 区块链存证记录表（tea_chain）
type TeaChain struct {
	ID           uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BatchID      string    `gorm:"size:64;uniqueIndex;not null" json:"batch_id"`
	DataHash     string    `gorm:"size:64;not null" json:"data_hash"`
	BlockTime    int64     `json:"block_time"`
	ContractAddr string    `gorm:"column:contract_address;size:64" json:"contract_address"`
	TxHash       string    `gorm:"size:64" json:"tx_hash"`
	ChainStatus  string    `gorm:"size:20;default:'success'" json:"chain_status"`
	CreatedAt    time.Time `json:"created_at"`
}

// TeaAudit 用户与消费者溯源审核记录表（tea_audit）
type TeaAudit struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	BatchID   string    `gorm:"size:64;index;not null" json:"batch_id"`
	Reviewer  string    `gorm:"size:64;not null" json:"reviewer"`
	Role      string    `gorm:"size:20" json:"role"`
	Result    string    `gorm:"size:20;not null" json:"result"` // pass / doubt
	Opinion   string    `gorm:"size:255" json:"opinion"`
	CreatedAt time.Time `json:"created_at"`
}

func AutoMigrateTables() []interface{} {
	return []interface{}{
		&User{}, &TeaLand{}, &TeaBatch{}, &TeaPlant{},
		&TeaProcess{}, &TeaLogistics{}, &TeaChain{}, &TeaAudit{},
	}
}

func (User) TableName() string        { return "user" }
func (TeaLand) TableName() string     { return "tea_land" }
func (TeaBatch) TableName() string    { return "tea_batch" }
func (TeaPlant) TableName() string    { return "tea_plant" }
func (TeaProcess) TableName() string  { return "tea_process" }
func (TeaLogistics) TableName() string { return "tea_logistics" }
func (TeaChain) TableName() string    { return "tea_chain" }
func (TeaAudit) TableName() string    { return "tea_audit" }
