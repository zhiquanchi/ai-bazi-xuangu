<template>
  <div class="stock-result">
    <!-- AI解读 -->
    <el-card class="section-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <el-icon><MagicStick /></el-icon>
          <span>AI八字解读</span>
        </div>
      </template>
      <p class="interpretation">{{ result.bazi_interpretation }}</p>
    </el-card>

    <!-- 市场展望 -->
    <el-card class="section-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <el-icon><TrendCharts /></el-icon>
          <span>市场展望</span>
        </div>
      </template>
      <p class="outlook">{{ result.market_outlook }}</p>
    </el-card>

    <!-- 选股推荐 -->
    <el-card class="section-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <el-icon><DataAnalysis /></el-icon>
          <span>八字选股推荐</span>
          <el-tag type="warning" size="small">{{ result.recommendations?.length || 0 }} 个板块</el-tag>
        </div>
      </template>

      <el-collapse v-if="result.recommendations?.length" accordion>
        <el-collapse-item
          v-for="(rec, idx) in result.recommendations"
          :key="idx"
          :name="idx"
        >
          <template #title>
            <div class="rec-title">
              <el-tag type="primary" size="small">{{ rec.sector }}</el-tag>
              <el-tag :type="getRiskType(rec.risk_level)" size="small">
                风险：{{ rec.risk_level }}
              </el-tag>
              <el-tag type="info" size="small">{{ rec.time_horizon }}</el-tag>
            </div>
          </template>

          <div class="rec-content">
            <p class="rec-reason">
              <el-icon><InfoFilled /></el-icon>
              {{ rec.reason }}
            </p>

            <el-table :data="rec.stocks" size="small" class="stock-table" stripe>
              <el-table-column prop="code" label="代码" min-width="80" />
              <el-table-column prop="name" label="名称" min-width="90" />
              <el-table-column prop="reason" label="推荐原因" min-width="150" show-overflow-tooltip />
            </el-table>
          </div>
        </el-collapse-item>
      </el-collapse>

      <el-empty v-else description="暂无推荐数据" />
    </el-card>

    <!-- 操作建议 -->
    <el-card class="section-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <el-icon><Aim /></el-icon>
          <span>操作建议</span>
        </div>
      </template>
      <p class="advice">{{ result.operation_advice }}</p>
    </el-card>

    <!-- 风险提示 -->
    <el-alert
      :title="result.risk_warning"
      type="warning"
      :closable="false"
      show-icon
      class="risk-alert"
    />
  </div>
</template>

<script setup lang="ts">
import { MagicStick, TrendCharts, DataAnalysis, InfoFilled, Aim } from '@element-plus/icons-vue'
import type { AIAnalysisResponse } from '../api'

defineProps<{ result: AIAnalysisResponse }>()

function getRiskType(risk: string): 'success' | 'warning' | 'danger' | 'info' {
  if (risk?.includes('低')) return 'success'
  if (risk?.includes('高')) return 'danger'
  return 'warning'
}
</script>

<style scoped>
.stock-result { display: flex; flex-direction: column; gap: 16px; }
.section-card { width: 100%; }
.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 15px;
  font-weight: 600;
  flex-wrap: wrap;
}
.interpretation, .outlook, .advice {
  line-height: 1.8;
  color: #333;
  margin: 0;
  font-size: 14px;
  word-break: break-word;
}
.rec-title {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
}
.rec-content { padding: 8px 0; }
.rec-reason {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  color: #555;
  line-height: 1.6;
  margin-bottom: 12px;
  font-size: 13px;
  word-break: break-word;
}
.stock-table { margin-top: 8px; }
.risk-alert { margin-top: 4px; }

/* 移动端适配 */
@media (max-width: 767px) {
  .stock-result { gap: 12px; }
  .card-header { font-size: 14px; }
  .section-card :deep(.el-card__body) { padding: 12px; }
  .interpretation, .outlook, .advice { font-size: 13px; }
  .stock-table :deep(.el-table__header th),
  .stock-table :deep(.el-table__body td) { padding: 6px 4px; font-size: 12px; }
  .rec-title :deep(.el-tag) { font-size: 11px; }
}
</style>
