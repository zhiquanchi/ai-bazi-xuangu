package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"ai-bazi-xuangu/internal/bazi"
)

// StockRecommendation 股票推荐结果
type StockRecommendation struct {
	Sector      string   `json:"sector"`       // 板块
	Reason      string   `json:"reason"`       // 推荐理由
	Stocks      []Stock  `json:"stocks"`       // 推荐股票
	RiskLevel   string   `json:"risk_level"`   // 风险等级
	TimeHorizon string   `json:"time_horizon"` // 投资周期
}

// Stock 股票信息
type Stock struct {
	Code   string `json:"code"`   // 股票代码
	Name   string `json:"name"`   // 股票名称
	Reason string `json:"reason"` // 推荐原因
}

// AIAnalysisRequest AI分析请求
type AIAnalysisRequest struct {
	Analysis *bazi.BaZiAnalysis `json:"analysis"`
	Question string             `json:"question"`
}

// AIAnalysisResponse AI分析响应
type AIAnalysisResponse struct {
	BaZiInterpretation string                `json:"bazi_interpretation"` // 八字解读
	MarketOutlook      string                `json:"market_outlook"`      // 市场展望
	Recommendations    []StockRecommendation `json:"recommendations"`     // 股票推荐
	OperationAdvice    string                `json:"operation_advice"`    // 操作建议
	RiskWarning        string                `json:"risk_warning"`        // 风险提示
}

// openAIMessage OpenAI消息格式
type openAIMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// openAIRequest OpenAI请求格式
type openAIRequestBody struct {
	Model    string          `json:"model"`
	Messages []openAIMessage `json:"messages"`
}

// openAIResponse OpenAI响应格式
type openAIResponse struct {
	Choices []struct {
		Message openAIMessage `json:"message"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// AnalyzeWithAI 调用AI进行深度八字选股分析
func AnalyzeWithAI(ctx context.Context, req *AIAnalysisRequest) (*AIAnalysisResponse, error) {
	apiKey := os.Getenv("OPENAI_API_KEY")
	apiBase := os.Getenv("OPENAI_API_BASE")
	model := os.Getenv("AI_MODEL")

	if apiBase == "" {
		apiBase = "https://api.openai.com"
	}
	if model == "" {
		model = "gpt-4o-mini"
	}

	if apiKey == "" || apiKey == "your_api_key_here" {
		// 无API Key或使用占位符时返回模拟结果
		return mockAIResponse(req.Analysis), nil
	}

	prompt := buildPrompt(req)

	reqBody := openAIRequestBody{
		Model: model,
		Messages: []openAIMessage{
			{
				Role: "system",
				Content: "你是一位精通中国传统命理学与现代股票市场的专家分析师。" +
					"你能结合八字五行理论，分析当事人的命理特征，" +
					"并据此推荐适合其五行喜用神的股票板块和个股。" +
					"请用专业、客观的语言进行分析，并在回复末尾注明投资有风险，入市需谨慎。" +
					"请以JSON格式返回分析结果，字段包含：bazi_interpretation、market_outlook、recommendations(数组，每项含sector、reason、stocks、risk_level、time_horizon)、operation_advice、risk_warning。",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("请求序列化失败: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST",
		apiBase+"/v1/chat/completions",
		bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+apiKey)

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("AI请求失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var aiResp openAIResponse
	if err := json.Unmarshal(respBody, &aiResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if aiResp.Error != nil {
		return nil, fmt.Errorf("AI返回错误: %s", aiResp.Error.Message)
	}

	if len(aiResp.Choices) == 0 {
		return nil, fmt.Errorf("AI无返回内容")
	}

	content := aiResp.Choices[0].Message.Content

	// 尝试解析JSON响应
	var result AIAnalysisResponse
	// 提取JSON内容（处理可能的markdown代码块）
	jsonContent := extractJSON(content)
	if err := json.Unmarshal([]byte(jsonContent), &result); err != nil {
		// 如果JSON解析失败，作为纯文本处理
		result.BaZiInterpretation = content
		result.RiskWarning = "投资有风险，入市需谨慎。本分析仅供参考，不构成投资建议。"
	}

	return &result, nil
}

// buildPrompt 构建AI提示词
func buildPrompt(req *AIAnalysisRequest) string {
	a := req.Analysis
	prompt := fmt.Sprintf(`请根据以下八字命理信息，进行深度八字选股分析：

## 八字基本信息
- 年柱：%s%s
- 月柱：%s%s  
- 日柱：%s%s（日主）
- 时柱：%s%s
- 当前大运：%s
- 流年：%s

## 五行分析
- 木：%d个 | 火：%d个 | 土：%d个 | 金：%d个 | 水：%d个
- 日主强弱：%s
- 喜用神：%s（需要补充的五行）
- 忌仇神：%s（需要避开的五行）

## 分析要求
1. 结合八字五行喜用神，分析当前大运和流年对投资运势的影响
2. 推荐3-5个最适合喜用神对应的A股板块，每个板块推荐2-3只具体股票
3. 分析当前时机是否适合入市，以及推荐的操作策略
4. 必须包含风险提示

请严格按照JSON格式返回，不要包含额外的文字说明。`,
		a.BaZi.NianGan, a.BaZi.NianZhi,
		a.BaZi.YueGan, a.BaZi.YueZhi,
		a.BaZi.RiGan, a.BaZi.RiZhi,
		a.BaZi.ShiGan, a.BaZi.ShiZhi,
		a.BaZi.DaYun, a.BaZi.LiuNian,
		a.WuXingCount.Mu, a.WuXingCount.Huo, a.WuXingCount.Tu, a.WuXingCount.Jin, a.WuXingCount.Shui,
		a.RiZhu, a.XiYong, a.JiChou,
	)

	if req.Question != "" {
		prompt += "\n\n## 用户追加问题\n" + req.Question
	}

	return prompt
}

// extractJSON 从可能含markdown的文本中提取JSON
func extractJSON(content string) string {
	// 查找```json...```或```...```包裹
	start := -1
	end := -1
	for i := 0; i < len(content)-2; i++ {
		if content[i] == '{' && start == -1 {
			start = i
		}
		if content[i] == '}' {
			end = i
		}
	}
	if start != -1 && end != -1 && end > start {
		return content[start : end+1]
	}
	return content
}

// mockAIResponse 模拟AI响应（无API Key时使用）
func mockAIResponse(a *bazi.BaZiAnalysis) *AIAnalysisResponse {
	sectors := a.FavorSector
	if len(sectors) == 0 {
		sectors = []string{"综合板块"}
	}

	var recommendations []StockRecommendation
	for i, sector := range sectors {
		if i >= 3 {
			break
		}
		recommendations = append(recommendations, StockRecommendation{
			Sector: sector,
			Reason: fmt.Sprintf("您的喜用神为%s，%s行业五行属性与之相符，当前大运%s有利于该板块发展。",
				a.XiYong, sector, a.BaZi.DaYun),
			Stocks: []Stock{
				{Code: "模拟代码", Name: sector + "龙头", Reason: "行业龙头，基本面稳健"},
			},
			RiskLevel:   "中等",
			TimeHorizon: "中长期（3-12个月）",
		})
	}

	return &AIAnalysisResponse{
		BaZiInterpretation: a.Description,
		MarketOutlook:      fmt.Sprintf("当前大运%s，流年%s，结合五行分析，整体投资运势%s。建议把握喜用神%s对应的行业机会。", a.BaZi.DaYun, a.BaZi.LiuNian, a.RiZhu, a.XiYong),
		Recommendations:    recommendations,
		OperationAdvice:    "建议分批建仓，控制仓位不超过总资产的30%，设置止损位。",
		RiskWarning:        "⚠️ 投资有风险，入市需谨慎。八字命理分析仅为参考维度，不构成任何投资建议。股市有风险，请根据自身风险承受能力理性投资。",
	}
}
