package handler

import (
	"net/http"
	"strconv"
	"time"

	"ai-bazi-xuangu/internal/ai"
	"ai-bazi-xuangu/internal/bazi"

	"github.com/gin-gonic/gin"
)

// Handler HTTP处理器
type Handler struct{}

// NewHandler 创建处理器
func NewHandler() *Handler {
	return &Handler{}
}

// AnalyzeRequest 分析请求
type AnalyzeRequest struct {
	BirthDate string `json:"birth_date" binding:"required"` // 格式: 1990-05-15
	BirthHour int    `json:"birth_hour"`                    // 出生小时 0-23
	Gender    string `json:"gender"`                        // male/female
	Question  string `json:"question"`                      // 用户追问
}

// AnalyzeResponse 分析响应
type AnalyzeResponse struct {
	BaZiAnalysis    *bazi.BaZiAnalysis   `json:"bazi_analysis"`
	AIResult        *ai.AIAnalysisResponse `json:"ai_result"`
}

// Analyze 八字分析入口
func (h *Handler) Analyze(c *gin.Context) {
	var req AnalyzeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
		return
	}

	birthTime, err := time.Parse("2006-01-02", req.BirthDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "日期格式错误，请使用YYYY-MM-DD格式"})
		return
	}

	if birthTime.Year() < 1900 || birthTime.Year() > 2100 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "出生年份需在1900-2100之间"})
		return
	}

	if req.BirthHour < 0 || req.BirthHour > 23 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "出生小时需在0-23之间"})
		return
	}

	// 计算八字
	bz, err := bazi.Calculate(birthTime, req.BirthHour)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "八字计算失败: " + err.Error()})
		return
	}

	// 八字分析
	analysis := bazi.Analyze(bz)

	// AI分析选股
	aiResult, err := ai.AnalyzeWithAI(c.Request.Context(), &ai.AIAnalysisRequest{
		Analysis: analysis,
		Question: req.Question,
	})
	if err != nil {
		// AI分析失败不影响基础结果返回
		c.JSON(http.StatusOK, gin.H{
			"bazi_analysis": analysis,
			"ai_result":     nil,
			"ai_error":      err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, AnalyzeResponse{
		BaZiAnalysis: analysis,
		AIResult:     aiResult,
	})
}

// GetBaZi 仅计算八字，不含AI分析
func (h *Handler) GetBaZi(c *gin.Context) {
	dateStr := c.Query("date")
	hourStr := c.Query("hour")

	if dateStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少date参数"})
		return
	}

	birthTime, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "日期格式错误"})
		return
	}

	hour := 0
	if hourStr != "" {
		hour, err = strconv.Atoi(hourStr)
		if err != nil || hour < 0 || hour > 23 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "小时格式错误"})
			return
		}
	}

	bz, err := bazi.Calculate(birthTime, hour)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	analysis := bazi.Analyze(bz)
	c.JSON(http.StatusOK, analysis)
}

// Health 健康检查
func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "AI八字选股系统",
		"time":    time.Now().Format(time.RFC3339),
	})
}
