package main

import (
	"log"
	"os"

	"ai-bazi-xuangu/internal/handler"
	"ai-bazi-xuangu/internal/router"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// 加载环境变量
	if err := godotenv.Load(); err != nil {
		log.Println("未找到.env文件，使用系统环境变量")
	}

	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	h := handler.NewHandler()
	r := router.Setup(h)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("AI八字选股系统后端启动，端口: %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("启动失败:", err)
	}
}
