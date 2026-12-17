<script setup lang="ts">
import type { DashboardTotals } from '~/types'

const props = defineProps<{
  totals: DashboardTotals
}>()

const { theme, tooltip } = useChartTheme()
const { formatUtilization } = useUtilization()

const formatNumber = (value: number) => value.toLocaleString('en-US')

const slices = computed(() => [
  { name: 'Assigned', value: props.totals.assignedIPs, color: theme.value.primary },
  { name: 'Reserved', value: props.totals.reservedIPs, color: theme.value.warning },
  { name: 'Free', value: props.totals.availableIPs, color: theme.value.muted }
])

const option = computed<ECOption>(() => ({
  backgroundColor: 'transparent',
  tooltip: {
    ...tooltip.value,
    trigger: 'item',
    formatter: '{b}: {c} ({d}%)'
  },
  legend: {
    bottom: 0,
    icon: 'circle',
    textStyle: { color: theme.value.text }
  },
  series: [
    {
      type: 'pie',
      radius: ['55%', '75%'],
      center: ['50%', '45%'],
      padAngle: 1,
      label: { show: false },
      data: slices.value.map(slice => ({
        name: slice.name,
        value: slice.value,
        itemStyle: { color: slice.color }
      }))
    }
  ]
}))

const summary = computed(() => slices.value
  .map(slice => `${slice.name} ${formatNumber(slice.value)}`)
  .join(', '))
</script>

<template>
  <div class="relative h-72" role="img" :aria-label="`Usable addresses: ${summary}`">
    <VChart :option="option" autoresize />

    <!-- In the hole of the donut, which sits a little above the middle. -->
    <div class="pointer-events-none absolute inset-x-0 top-[45%] -translate-y-1/2 text-center">
      <p class="text-2xl font-semibold">{{ formatUtilization(totals.utilization) }}</p>
      <p class="text-xs text-muted">of {{ formatNumber(totals.usableIPs) }} usable</p>
    </div>
  </div>
</template>
