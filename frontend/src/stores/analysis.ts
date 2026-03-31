import { defineStore } from 'pinia'
import { ref } from 'vue'
import { analyzeApi, type AnalyzeRequest, type AnalyzeResponse } from '../api'

export const useAnalysisStore = defineStore('analysis', () => {
  const loading = ref(false)
  const result = ref<AnalyzeResponse | null>(null)
  const error = ref<string | null>(null)

  async function analyze(req: AnalyzeRequest) {
    loading.value = true
    error.value = null
    result.value = null
    try {
      const res = await analyzeApi.analyze(req)
      result.value = res.data
    } catch (e: unknown) {
      const err = e as { response?: { data?: { error?: string } }; message?: string }
      error.value = err.response?.data?.error || err.message || '分析失败，请稍后重试'
    } finally {
      loading.value = false
    }
  }

  function reset() {
    result.value = null
    error.value = null
  }

  return { loading, result, error, analyze, reset }
})
