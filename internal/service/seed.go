package service

import (
	"time"

	"teachain/internal/db"
)

// Seed 预置演示数据，便于直接运行与答辩演示（仅首次启动执行）
func (s *Service) Seed() error {
	var count int64
	s.DB.Model(&db.User{}).Count(&count)
	if count > 0 {
		return nil
	}

	uAdmin := db.User{Username: "admin", Password: HashPassword("123456"), Role: "admin", Region: "信阳市", Contact: "13800000000", AuditStatus: 1}
	uFarmer := db.User{Username: "farmer1", Password: HashPassword("123456"), Role: "farmer", Region: "浉河区董家河镇", Contact: "13800000001", AuditStatus: 1}
	uProcess := db.User{Username: "processor1", Password: HashPassword("123456"), Role: "processor", Region: "浉河区", Contact: "13800000002", AuditStatus: 1}
	uLogistics := db.User{Username: "logistics1", Password: HashPassword("123456"), Role: "logistics", Region: "信阳市", Contact: "13800000003", AuditStatus: 1}
	uConsumer := db.User{Username: "consumer1", Password: HashPassword("123456"), Role: "consumer", Region: "信阳市", Contact: "13800000004", AuditStatus: 1}
	for _, u := range []*db.User{&uAdmin, &uFarmer, &uProcess, &uLogistics, &uConsumer} {
		if err := s.DB.Create(u).Error; err != nil {
			return err
		}
	}

	landApproved := db.TeaLand{
		LandCode: "XY-LAND-202603010900-2", UserID: uFarmer.ID, OriginVillage: "信阳市浉河区董家河镇车云山村",
		Altitude: 620, LandArea: 12.5, TeaVariety: "信阳群体种", CertFile: "车云山茶园资质证明.pdf",
		AuditStatus: 1, IsLock: true,
	}
	landPending := db.TeaLand{
		LandCode: GenerateLandCode(uFarmer.ID, time.Now().Add(-time.Hour)), UserID: uFarmer.ID,
		OriginVillage: "信阳市浉河区吴家店镇杨岗村", Altitude: 480, LandArea: 8.0,
		TeaVariety: "福鼎大白", CertFile: "杨岗村茶园承包合同.pdf", AuditStatus: 0, IsLock: false,
	}
	for _, l := range []*db.TeaLand{&landApproved, &landPending} {
		if err := s.DB.Create(l).Error; err != nil {
			return err
		}
	}

	batches := []db.TeaBatch{
		{ID: "XY-BATCH-20260418-A1B2C3", LandID: landApproved.ID, PickTime: "2026-04-18 08:30", TeaCategory: "明前特级信阳毛尖", EstYield: 36.5, BatchStatus: "created", QRToken: "demo-mingqian-a1b2c3"},
		{ID: "XY-BATCH-20260422-D4E5F6", LandID: landApproved.ID, PickTime: "2026-04-22 09:10", TeaCategory: "雨前一级信阳毛尖", EstYield: 52.0, BatchStatus: "created", QRToken: "demo-yuqian-d4e5f6"},
	}
	for i := range batches {
		if err := s.DB.Create(&batches[i]).Error; err != nil {
			return err
		}
		bid := batches[i].ID
		if err := s.DB.Create(&db.TeaPlant{
			BatchID: bid, FertilizeRec: "2026-03-05 施用有机肥 150kg/亩", WeedRecord: "2026-03-28 人工除草",
			PestRecord: "2026-04-02 生物防治，无化学农药", PickPerson: "张茶农等6人",
		}).Error; err != nil {
			return err
		}
		if err := s.DB.Create(&db.TeaProcess{
			BatchID: bid, ProcessTime: "2026-04-18 15:00", FryCraft: "生锅杀青—熟锅理条—竹匾烘焙（传统手工炒制）",
			Equipment: "传统铁锅+电烘箱", ProcessPerson: "李师傅", Remark: "含水率控制 5.8%",
		}).Error; err != nil {
			return err
		}
		if err := s.DB.Create(&db.TeaLogistics{
			BatchID: bid, InTime: "2026-04-18 18:20", StorageTemp: "0~4℃", StorageHumidity: "45%",
			Vehicle: "豫S·T8866 冷藏厢式货车", TransferNode: "浉河区茶产品集散中心",
			CirculateTime: "2026-04-19 10:00", DealerInfo: "信阳毛尖直营店（浉河区）",
			StoreName: "车云山茶庄·信阳旗舰店", SaleTime: "2026-04-20 14:30",
		}).Error; err != nil {
			return err
		}
		if _, err := s.UploadHashToChain(bid, uFarmer.Username); err != nil {
			return err
		}
	}
	return nil
}
