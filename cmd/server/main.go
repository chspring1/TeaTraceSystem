package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"teachain/internal/api"
	"teachain/internal/chain"
	"teachain/internal/db"
	"teachain/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	webDir := os.Getenv("WEB_DIR")
	if webDir == "" {
		webDir = "web"
	}
	chainPath := os.Getenv("CHAIN_PATH")
	if chainPath == "" {
		chainPath = filepath.Join("data", "chain.json")
	}

	database, err := db.Open()
	if err != nil {
		log.Fatal(err)
	}
	ledger, err := chain.New(chainPath)
	if err != nil {
		log.Fatal(err)
	}
	svc := service.New(database, ledger)
	if err := svc.Seed(); err != nil {
		log.Fatalf("初始化演示数据失败: %v", err)
	}

	gin.SetMode(gin.ReleaseMode)
	router := api.NewRouter(svc, webDir)
	addr := "127.0.0.1:" + port
	fmt.Printf("====================================================\n")
	fmt.Printf(" 基于区块链的信阳毛尖茶叶全生命周期溯源系统 已启动\n")
	fmt.Printf(" 访问地址: http://%s\n", addr)
	fmt.Printf(" 演示账号: admin / farmer1 / processor1 / logistics1 (密码均为 123456)\n")
	fmt.Printf(" 链上合约: %s\n", chain.ContractAddress)
	fmt.Printf("====================================================\n")
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}
