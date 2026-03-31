<template>
  <el-card class="bazi-card" shadow="hover">
    <template #header>
      <div class="card-header">
        <el-icon><Grid /></el-icon>
        <span>八字命盘</span>
        <el-tag :type="analysis.ri_zhu === '身强' ? 'success' : 'warning'" size="small">
          {{ analysis.ri_zhu }}
        </el-tag>
      </div>
    </template>

    <!-- 八字表格 -->
    <div class="ganzhi-grid">
      <div v-for="(col, idx) in columns" :key="idx" class="ganzhi-col">
        <div class="col-label">{{ col.label }}</div>
        <div class="tian-gan" :class="getWuXingClass(col.gan)">{{ col.gan }}</div>
        <div class="di-zhi" :class="getWuXingClass(col.zhi)">{{ col.zhi }}</div>
        <div class="wuxing-tags">
          <el-tag size="small" :color="getWuXingColor(col.gan)" effect="plain">
            {{ getWuXing(col.gan, 'gan') }}
          </el-tag>
          <el-tag size="small" :color="getWuXingColor(col.zhi)" effect="plain">
            {{ getWuXing(col.zhi, 'zhi') }}
          </el-tag>
        </div>
      </div>
    </div>

    <!-- 大运流年 -->
    <el-divider />
    <div class="yunian-row">
      <div class="yunian-item">
        <span class="yunian-label">当前大运</span>
        <el-tag type="primary" size="large">{{ analysis.bazi.da_yun }}</el-tag>
      </div>
      <div class="yunian-item">
        <span class="yunian-label">流年</span>
        <el-tag type="success" size="large">{{ analysis.bazi.liu_nian }}</el-tag>
      </div>
    </div>

    <!-- 喜忌神 -->
    <el-divider />
    <div class="xiji-row">
      <div class="xiji-item">
        <span class="xiji-label">喜用神</span>
        <el-tag :color="getWuXingColor(analysis.xi_yong)" size="large" class="xi-tag">
          {{ analysis.xi_yong }}（宜补）
        </el-tag>
      </div>
      <div class="xiji-item">
        <span class="xiji-label">忌仇神</span>
        <el-tag type="danger" size="large">{{ analysis.ji_chou }}（宜避）</el-tag>
      </div>
    </div>
  </el-card>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Grid } from '@element-plus/icons-vue'
import type { BaZiAnalysis } from '../api'

const props = defineProps<{ analysis: BaZiAnalysis }>()

const WU_XING_GAN: Record<string, string> = {
  甲: '木', 乙: '木', 丙: '火', 丁: '火', 戊: '土',
  己: '土', 庚: '金', 辛: '金', 壬: '水', 癸: '水',
}
const WU_XING_ZHI: Record<string, string> = {
  子: '水', 亥: '水', 寅: '木', 卯: '木', 巳: '火', 午: '火',
  申: '金', 酉: '金', 辰: '土', 戌: '土', 丑: '土', 未: '土',
}
const WU_XING_COLORS: Record<string, string> = {
  木: '#4CAF50', 火: '#F44336', 土: '#FF9800', 金: '#B0A030', 水: '#2196F3',
}

const columns = computed(() => [
  { label: '时柱', gan: props.analysis.bazi.shi_gan, zhi: props.analysis.bazi.shi_zhi },
  { label: '日柱', gan: props.analysis.bazi.ri_gan, zhi: props.analysis.bazi.ri_zhi },
  { label: '月柱', gan: props.analysis.bazi.yue_gan, zhi: props.analysis.bazi.yue_zhi },
  { label: '年柱', gan: props.analysis.bazi.nian_gan, zhi: props.analysis.bazi.nian_zhi },
])

function getWuXing(char: string, type: 'gan' | 'zhi') {
  return type === 'gan' ? WU_XING_GAN[char] || '' : WU_XING_ZHI[char] || ''
}

function getWuXingColor(char: string) {
  const wx = WU_XING_GAN[char] || WU_XING_ZHI[char] || char
  return WU_XING_COLORS[wx] || '#999'
}

function getWuXingClass(char: string) {
  const wx = WU_XING_GAN[char] || WU_XING_ZHI[char] || ''
  return `wx-${wx}`
}
</script>

<style scoped>
.bazi-card { width: 100%; }
.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 16px;
  font-weight: 600;
}
.ganzhi-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
  text-align: center;
}
.ganzhi-col {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  padding: 12px 8px;
  border-radius: 8px;
  background: #f8f9ff;
  border: 1px solid #e8eaf6;
}
.col-label { font-size: 12px; color: #999; }
.tian-gan, .di-zhi {
  font-size: 28px;
  font-weight: 700;
  line-height: 1;
}
.wx-木 { color: #4CAF50; }
.wx-火 { color: #F44336; }
.wx-土 { color: #FF9800; }
.wx-金 { color: #B0A030; }
.wx-水 { color: #2196F3; }
.wuxing-tags { display: flex; gap: 4px; flex-wrap: wrap; justify-content: center; }
.yunian-row, .xiji-row {
  display: flex;
  justify-content: space-around;
  align-items: center;
}
.yunian-item, .xiji-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
}
.yunian-label, .xiji-label {
  font-size: 12px;
  color: #999;
}
.xi-tag { color: #fff !important; }

/* 移动端适配 */
@media (max-width: 767px) {
  .ganzhi-grid { gap: 6px; }
  .ganzhi-col { padding: 8px 4px; }
  .tian-gan, .di-zhi { font-size: 22px; }
  .col-label { font-size: 11px; }
  .wuxing-tags :deep(.el-tag) { font-size: 11px; padding: 0 4px; }
  .yunian-row, .xiji-row { flex-wrap: wrap; gap: 12px; }
}
</style>
