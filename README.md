# AI八字选股系统

> 融合中国传统八字命理五行学说与现代AI技术，为用户推荐与个人命理喜用神相契合的股票板块。

⚠️ **免责声明**：本系统仅供学习娱乐参考，不构成任何投资建议。股市有风险，入市需谨慎。

---

## 技术栈

| 层次 | 技术 |
|------|------|
| 后端 | Go + Gin + 八字算法 |
| 前端 | Vue3 + TypeScript + Element Plus + ECharts |
| AI   | OpenAI GPT API（兼容任意兼容接口） |

---

## 功能特性

- 🔢 **精准八字计算**：根据出生年月日时计算四柱八字
- ☯️ **五行分析**：统计五行强弱，判断日主强弱，确定喜用神
- 🤖 **AI智能选股**：调用大语言模型结合命理数据推荐A股板块和个股
- 📊 **五行雷达图**：ECharts可视化五行分布
- 💬 **追问功能**：支持用户追加问题进行深度分析

---

## 快速开始

### 1. 后端

```bash
cd backend

# 复制环境变量配置
copy .env.example .env
# 编辑 .env 填入 OPENAI_API_KEY

# 安装依赖
go mod tidy

# 启动
go run cmd/server/main.go
```

后端默认运行在 `http://localhost:8080`

### 2. 前端

```bash
cd frontend
npm install
npm run dev
```

前端默认运行在 `http://localhost:5173`

---

## 环境变量

### 后端 (`backend/.env`)

| 变量名 | 必填 | 说明 | 默认值 |
|--------|------|------|--------|
| `OPENAI_API_KEY` | 是 | OpenAI API密钥 | - |
| `OPENAI_API_BASE` | 否 | API基础地址（可替换为代理） | `https://api.openai.com` |
| `AI_MODEL` | 否 | 使用的模型名称 | `gpt-4o-mini` |
| `PORT` | 否 | 服务端口 | `8080` |
| `GIN_MODE` | 否 | 运行模式 | `debug` |

---

## API文档

### POST `/api/v1/analyze` - 八字AI选股分析

**请求体**：
```json
{
  "birth_date": "1990-05-15",
  "birth_hour": 10,
  "gender": "male",
  "question": "当前适合入市吗？"
}
```

**响应**：
```json
{
  "bazi_analysis": {
    "bazi": { "nian_gan": "庚", "nian_zhi": "午", ... },
    "wuxing_count": { "mu": 2, "huo": 3, "tu": 1, "jin": 1, "shui": 1 },
    "ri_zhu": "身弱",
    "xi_yong": "火",
    "ji_chou": "金",
    "favor_sector": ["电子科技", "能源电力", ...],
    "description": "综合描述..."
  },
  "ai_result": {
    "bazi_interpretation": "...",
    "market_outlook": "...",
    "recommendations": [...],
    "operation_advice": "...",
    "risk_warning": "..."
  }
}
```

### GET `/api/v1/bazi?date=1990-05-15&hour=10` - 仅计算八字

### GET `/api/v1/health` - 健康检查

---

## 八字选股原理

1. **计算四柱**：根据出生时间推算年柱、月柱、日柱、时柱
2. **五行统计**：对8个字（4干4支）的五行属性进行计数
3. **判断强弱**：分析日主（日干）是否得到足够支撑
4. **确定喜用**：身弱喜印比，身强喜食财官
5. **板块映射**：
   - 喜用神为**木** → 农林医药、文化传媒
   - 喜用神为**火** → 电子科技、新能源、半导体
   - 喜用神为**土** → 房地产、建筑、矿产
   - 喜用神为**金** → 金融证券、钢铁有色、机械
   - 喜用神为**水** → 航运物流、旅游酒店、贸易
6. **AI深化分析**：结合大运流年，由AI进行详细解读和个股推荐

---

## 项目结构

```
ai-bazi-xuangu/
├── backend/
│   ├── cmd/server/main.go          # 程序入口
│   ├── internal/
│   │   ├── bazi/
│   │   │   ├── types.go            # 数据结构定义
│   │   │   └── calculator.go       # 八字计算与分析
│   │   ├── ai/
│   │   │   └── analyzer.go         # AI分析调用（OpenAI兼容）
│   │   ├── handler/
│   │   │   └── handler.go          # HTTP请求处理
│   │   └── router/
│   │       └── router.go           # 路由配置（含CORS）
│   ├── go.mod
│   └── .env.example
└── frontend/
    ├── src/
    │   ├── api/index.ts            # API调用封装
    │   ├── stores/analysis.ts      # Pinia状态管理
    │   ├── components/
    │   │   ├── BaZiCard.vue        # 八字命盘展示
    │   │   ├── WuXingChart.vue     # 五行雷达图
    │   │   └── StockResult.vue     # AI选股结果展示
    │   └── views/
    │       └── HomeView.vue        # 主页面
    └── .env
```
