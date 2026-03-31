<template>
  <div class="home-view">
    <!-- 顶部 Banner -->
    <div class="hero-banner">
      <div class="hero-content">
        <h1 class="hero-title">
          <span class="icon-yin-yang">☯</span>
          AI八字选股系统
        </h1>
        <p class="hero-subtitle">
          融合传统命理五行学说与现代AI技术，为您量身推荐与命理喜用神相契合的股票板块
        </p>
      </div>
    </div>

    <div class="main-content">
      <!-- 输入区域 -->
      <el-card class="input-card" shadow="always">
        <template #header>
          <div class="card-header">
            <el-icon><User /></el-icon>
            <span>输入出生信息</span>
          </div>
        </template>

        <el-form
          ref="formRef"
          :model="form"
          :rules="rules"
          :label-width="isMobile ? '80px' : '100px'"
          :size="isMobile ? 'default' : 'large'"
          label-position="top"
          @submit.prevent="handleAnalyze"
        >
          <el-row :gutter="24">
            <el-col :span="12" :xs="24">
              <el-form-item label="出生日期" prop="birth_date">
                <el-date-picker
                  v-model="form.birth_date"
                  type="date"
                  placeholder="选择出生日期"
                  format="YYYY-MM-DD"
                  value-format="YYYY-MM-DD"
                  :disabled-date="disabledDate"
                  :default-value="new Date(1990, 0, 1)"
                  style="width: 100%"
                />
              </el-form-item>
            </el-col>
            <el-col :span="12" :xs="24">
              <el-form-item label="出生时辰" prop="birth_hour">
                <el-select v-model="form.birth_hour" placeholder="选择出生时辰" style="width: 100%">
                  <el-option
                    v-for="h in hourOptions"
                    :key="h.value"
                    :label="h.label"
                    :value="h.value"
                  />
                </el-select>
              </el-form-item>
            </el-col>
            <el-col :span="12" :xs="24">
              <el-form-item label="性别" prop="gender">
                <el-radio-group v-model="form.gender">
                  <el-radio value="male">男</el-radio>
                  <el-radio value="female">女</el-radio>
                </el-radio-group>
              </el-form-item>
            </el-col>
            <el-col :span="24">
              <el-form-item label="追加问题">
                <el-input
                  v-model="form.question"
                  type="textarea"
                  :rows="2"
                  placeholder="可选：输入您想进一步了解的问题，如：当前适合入市吗？"
                />
              </el-form-item>
            </el-col>
          </el-row>

          <div class="form-actions">
            <el-button
              type="primary"
              size="large"
              :loading="store.loading"
              native-type="submit"
              icon="Search"
            >
              {{ store.loading ? 'AI分析中...' : '开始分析选股' }}
            </el-button>
            <el-button size="large" @click="handleReset">重置</el-button>
          </div>
        </el-form>
      </el-card>

      <!-- 错误提示 -->
      <el-alert
        v-if="store.error"
        :title="store.error"
        type="error"
        :closable="false"
        show-icon
        class="error-alert"
      />

      <!-- 加载中 -->
      <div v-if="store.loading" class="loading-container">
        <el-skeleton :rows="8" animated />
        <p class="loading-text">
          <el-icon class="rotating"><Loading /></el-icon>
          正在结合您的八字命理，进行AI智能分析选股，请稍候...
        </p>
      </div>

      <!-- 分析结果 -->
      <template v-if="store.result && !store.loading">
        <el-row :gutter="24" class="result-row">
          <!-- 左侧：八字命盘 + 五行图 -->
          <el-col :span="10" :xs="24" :sm="24" :md="10">
            <div class="left-panel">
              <BaZiCard :analysis="store.result.bazi_analysis" />

              <el-card shadow="hover" class="wuxing-card">
                <template #header>
                  <div class="card-header">
                    <el-icon><PieChart /></el-icon>
                    <span>五行分布图</span>
                  </div>
                </template>
                <WuXingChart :wuxing="store.result.bazi_analysis.wuxing_count" />
              </el-card>

              <!-- 综合描述 -->
              <el-card shadow="hover">
                <template #header>
                  <div class="card-header">
                    <el-icon><Document /></el-icon>
                    <span>命理综合描述</span>
                  </div>
                </template>
                <p class="desc-text">{{ store.result.bazi_analysis.description }}</p>
              </el-card>
            </div>
          </el-col>

          <!-- 右侧：AI选股结果 -->
          <el-col :span="14" :xs="24" :sm="24" :md="14">
            <div v-if="store.result.ai_result">
              <StockResult :result="store.result.ai_result" />
            </div>
            <el-alert
              v-else-if="store.result.ai_error"
              title="AI分析暂时不可用"
              :description="store.result.ai_error"
              type="warning"
              show-icon
              :closable="false"
            />
          </el-col>
        </el-row>
      </template>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, computed, onMounted, onUnmounted } from 'vue'
import { User, Loading, PieChart, Document } from '@element-plus/icons-vue'
import type { FormInstance, FormRules } from 'element-plus'
import { useAnalysisStore } from '../stores/analysis'
import BaZiCard from '../components/BaZiCard.vue'
import WuXingChart from '../components/WuXingChart.vue'
import StockResult from '../components/StockResult.vue'

const store = useAnalysisStore()
const formRef = ref<FormInstance>()

const windowWidth = ref(window.innerWidth)
const isMobile = computed(() => windowWidth.value < 768)

function onResize() { windowWidth.value = window.innerWidth }
onMounted(() => window.addEventListener('resize', onResize))
onUnmounted(() => window.removeEventListener('resize', onResize))

const form = reactive({
  birth_date: '',
  birth_hour: 0,
  gender: 'male',
  question: '',
})

const rules: FormRules = {
  birth_date: [{ required: true, message: '请选择出生日期', trigger: 'change' }],
  gender: [{ required: true, message: '请选择性别', trigger: 'change' }],
}

const hourOptions = Array.from({ length: 24 }, (_, i) => {
  const shiChen = [
    '子时(0点)', '子时(1点)', '丑时(2点)', '丑时(3点)',
    '寅时(4点)', '寅时(5点)', '卯时(6点)', '卯时(7点)',
    '辰时(8点)', '辰时(9点)', '巳时(10点)', '巳时(11点)',
    '午时(12点)', '午时(13点)', '未时(14点)', '未时(15点)',
    '申时(16点)', '申时(17点)', '酉时(18点)', '酉时(19点)',
    '戌时(20点)', '戌时(21点)', '亥时(22点)', '亥时(23点)',
  ]
  return { value: i, label: shiChen[i] }
})

function disabledDate(time: Date) {
  return time.getTime() < new Date(1900, 0, 1).getTime() || time.getTime() > Date.now()
}

async function handleAnalyze() {
  if (!formRef.value) return
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  await store.analyze({
    birth_date: form.birth_date,
    birth_hour: form.birth_hour,
    gender: form.gender,
    question: form.question,
  })
}

function handleReset() {
  formRef.value?.resetFields()
  store.reset()
}
</script>

<style scoped>
.home-view { min-height: 100vh; background: #f0f2f8; }

.hero-banner {
  background: linear-gradient(135deg, #1a237e 0%, #283593 40%, #3949ab 100%);
  padding: 48px 24px;
  text-align: center;
  position: relative;
  overflow: hidden;
}
.hero-banner::before {
  content: '';
  position: absolute;
  top: -50%;
  left: -50%;
  width: 200%;
  height: 200%;
  background: radial-gradient(circle, rgba(255,255,255,0.05) 0%, transparent 60%);
}
.hero-content { position: relative; z-index: 1; }
.hero-title {
  font-size: 2.4rem;
  color: #fff;
  margin: 0 0 12px;
  font-weight: 700;
  letter-spacing: 2px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 12px;
}
.icon-yin-yang { font-size: 2rem; }
.hero-subtitle {
  color: rgba(255,255,255,0.85);
  font-size: 1rem;
  max-width: 600px;
  margin: 0 auto;
  line-height: 1.8;
}

.main-content {
  max-width: 1200px;
  margin: 0 auto;
  padding: 24px 16px;
}

.input-card { margin-bottom: 20px; }
.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 15px;
  font-weight: 600;
}
.form-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  margin-top: 8px;
}

.error-alert { margin-bottom: 16px; }

.loading-container { text-align: center; padding: 24px; }
.loading-text {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  color: #666;
  margin-top: 16px;
}
.rotating {
  animation: spin 1.5s linear infinite;
}
@keyframes spin { from { transform: rotate(0deg); } to { transform: rotate(360deg); } }

.result-row { margin-top: 16px; }
.left-panel { display: flex; flex-direction: column; gap: 16px; }
.desc-text {
  line-height: 1.8;
  color: #444;
  margin: 0;
  font-size: 14px;
}

/* ===== 移动端适配 (< 768px) ===== */
@media (max-width: 767px) {
  .hero-banner { padding: 28px 16px; }
  .hero-title {
    font-size: 1.5rem;
    flex-wrap: wrap;
    gap: 6px;
    letter-spacing: 1px;
  }
  .icon-yin-yang { font-size: 1.4rem; }
  .hero-subtitle {
    font-size: 0.85rem;
    line-height: 1.6;
    padding: 0 8px;
  }
  .main-content { padding: 12px 10px; }
  .input-card :deep(.el-card__body) { padding: 12px; }
  .form-actions {
    flex-direction: column;
    align-items: stretch;
  }
  .form-actions .el-button { width: 100%; }
  .result-row { margin-top: 12px; }
  .left-panel { gap: 12px; }
  .result-row :deep(.el-col) { margin-bottom: 12px; }
}

/* ===== 平板适配 (768px - 1023px) ===== */
@media (min-width: 768px) and (max-width: 1023px) {
  .hero-title { font-size: 2rem; }
  .main-content { padding: 20px 16px; }
}
</style>
