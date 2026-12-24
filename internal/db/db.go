package db

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Open 打开数据库。默认使用免配置的 SQLite 文件；
// 设置 DB_DRIVER=mysql 与 MYSQL_DSN 时切换到论文中的 MySQL 8.0。
func Open() (*gorm.DB, error) {
	var dialector gorm.Dialector
	if os.Getenv("DB_DRIVER") == "mysql" {
		dsn := os.Getenv("MYSQL_DSN")
		if dsn == "" {
			dsn = "root:root@tcp(127.0.0.1:3306)/teatrace?charset=utf8mb4&parseTime=True&loc=Local"
		}
		dialector = mysql.Open(dsn)
	} else {
		dbPath := os.Getenv("SQLITE_PATH")
		if dbPath == "" {
			dbPath = filepath.Join("data", "teatrace.db")
		}
		if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
			return nil, err
		}
		dialector = sqlite.Open(dbPath)
	}

	database, err := gorm.Open(dialector, &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}
	if err := database.AutoMigrate(AutoMigrateTables()...); err != nil {
		return nil, fmt.Errorf("建表失败: %w", err)
	}
	return database, nil
}
