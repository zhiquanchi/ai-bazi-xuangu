package router

import (
	"ai-bazi-xuangu/internal/handler"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Setup 配置路由
func Setup(h *handler.Handler) *gin.Engine {
	r := gin.Default()

	// CORS配置
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:3000", "http://127.0.0.1:5173"},
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: false,
	}))

	// API路由
	api := r.Group("/api/v1")
	{
		api.GET("/health", h.Health)
		api.GET("/bazi", h.GetBaZi)
		api.POST("/analyze", h.Analyze)
	}

	return r
}
