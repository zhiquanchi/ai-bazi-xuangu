import axios from 'axios'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1',
  timeout: 60000,
  headers: {
    'Content-Type': 'application/json',
  },
})

export interface AnalyzeRequest {
  birth_date: string
  birth_hour: number
  gender: string
  question?: string
}

export interface WuXingCount {
  mu: number
  huo: number
  tu: number
  jin: number
  shui: number
}

export interface BaZi {
  nian_gan: string
  nian_zhi: string
  yue_gan: string
  yue_zhi: string
  ri_gan: string
  ri_zhi: string
  shi_gan: string
  shi_zhi: string
  da_yun: string
  liu_nian: string
}

export interface BaZiAnalysis {
  bazi: BaZi
  wuxing_count: WuXingCount
  ri_zhu: string
  xi_yong: string
  ji_chou: string
  favor_sector: string[]
  description: string
}

export interface Stock {
  code: string
  name: string
  reason: string
}

export interface StockRecommendation {
  sector: string
  reason: string
  stocks: Stock[]
  risk_level: string
  time_horizon: string
}

export interface AIAnalysisResponse {
  bazi_interpretation: string
  market_outlook: string
  recommendations: StockRecommendation[]
  operation_advice: string
  risk_warning: string
}

export interface AnalyzeResponse {
  bazi_analysis: BaZiAnalysis
  ai_result: AIAnalysisResponse | null
  ai_error?: string
}

export const analyzeApi = {
  analyze(req: AnalyzeRequest) {
    return api.post<AnalyzeResponse>('/analyze', req)
  },
  getBazi(date: string, hour = 0) {
    return api.get<BaZiAnalysis>('/bazi', { params: { date, hour } })
  },
  health() {
    return api.get('/health')
  },
}

export default api
