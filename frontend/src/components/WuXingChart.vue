<template>
  <div class="wuxing-chart">
    <div ref="chartRef" class="chart-container"></div>
    <div class="wuxing-legend">
      <div v-for="item in wuXingData" :key="item.name" class="legend-item">
        <span class="legend-dot" :style="{ background: item.color }"></span>
        <span class="legend-label">{{ item.name }}（{{ item.value }}）</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, watch, computed } from 'vue'
import * as echarts from 'echarts/core'
import { RadarChart } from 'echarts/charts'
import { TooltipComponent, LegendComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import type { WuXingCount } from '../api'

echarts.use([RadarChart, TooltipComponent, LegendComponent, CanvasRenderer])

const props = defineProps<{ wuxing: WuXingCount }>()

const chartRef = ref<HTMLElement>()
let chart: echarts.ECharts | null = null
let resizeObserver: ResizeObserver | null = null

const COLORS: Record<string, string> = {
  木: '#4CAF50',
  火: '#F44336',
  土: '#FF9800',
  金: '#FFC107',
  水: '#2196F3',
}

const wuXingData = computed(() => [
  { name: '木', value: props.wuxing.mu, color: COLORS['木'] },
  { name: '火', value: props.wuxing.huo, color: COLORS['火'] },
  { name: '土', value: props.wuxing.tu, color: COLORS['土'] },
  { name: '金', value: props.wuxing.jin, color: COLORS['金'] },
  { name: '水', value: props.wuxing.shui, color: COLORS['水'] },
])

function initChart() {
  if (!chartRef.value) return
  chart = echarts.init(chartRef.value)
  updateChart()
}

function updateChart() {
  if (!chart) return
  const data = wuXingData.value
  chart.setOption({
    radar: {
      indicator: data.map((d) => ({ name: d.name, max: 8 })),
      shape: 'polygon',
      splitNumber: 4,
      axisName: { color: '#666', fontSize: 14 },
      splitLine: { lineStyle: { color: '#ddd' } },
      splitArea: { areaStyle: { color: ['#f9f9f9', '#fff'] } },
    },
    series: [
      {
        type: 'radar',
        data: [
          {
            value: data.map((d) => d.value),
            name: '五行分布',
            areaStyle: { color: 'rgba(64, 158, 255, 0.2)' },
            lineStyle: { color: '#409EFF', width: 2 },
            itemStyle: { color: '#409EFF' },
            symbol: 'circle',
            symbolSize: 8,
          },
        ],
      },
    ],
    tooltip: { trigger: 'item' },
  })
}

onMounted(() => {
  initChart()
  if (chartRef.value) {
    resizeObserver = new ResizeObserver(() => { chart?.resize() })
    resizeObserver.observe(chartRef.value)
  }
})
onUnmounted(() => {
  resizeObserver?.disconnect()
  chart?.dispose()
})
watch(() => props.wuxing, updateChart, { deep: true })
</script>

<style scoped>
.wuxing-chart {
  display: flex;
  flex-direction: column;
  align-items: center;
  width: 100%;
}
.chart-container {
  width: 100%;
  max-width: 320px;
  aspect-ratio: 1;
  min-height: 200px;
}
.wuxing-legend {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  justify-content: center;
  margin-top: 8px;
}
.legend-item {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 13px;
  color: #555;
}
.legend-dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  display: inline-block;
}

@media (max-width: 767px) {
  .chart-container { max-width: 260px; min-height: 180px; }
  .wuxing-legend { gap: 8px; }
  .legend-item { font-size: 12px; }
}
</style>
