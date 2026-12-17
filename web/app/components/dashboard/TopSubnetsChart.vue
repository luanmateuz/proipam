<script setup lang="ts">
import { format, type ECElementEvent } from 'echarts/core'
import type { DashboardSubnetUsage } from '~/types'

const props = defineProps<{
  subnets: DashboardSubnetUsage[]
}>()

const { theme, tooltip, utilizationChartColor } = useChartTheme()
const { formatUtilization } = useUtilization()

const option = computed<ECOption>(() => ({
  backgroundColor: 'transparent',
  grid: { left: 8, right: 48, top: 8, bottom: 8, containLabel: true },
  tooltip: {
    ...tooltip.value,
    trigger: 'item',
    formatter: (params) => {
      const subnet = props.subnets[(params as { dataIndex: number }).dataIndex]

      if (!subnet) {
        return ''
      }

      // Subnet names are typed by the user and the tooltip is HTML.
      return [
        `<strong>${format.encodeHTML(subnet.cidrNotation)}</strong>`,
        format.encodeHTML(subnet.name),
        `${formatUtilization(subnet.utilization)} used`,
        `${subnet.allocatedIPs} of ${subnet.usableIPs} usable, ${subnet.availableIPs} free`
      ].join('<br>')
    }
  },
  xAxis: {
    type: 'value',
    min: 0,
    max: 100,
    axisLabel: { color: theme.value.muted, formatter: '{value}%' },
    splitLine: { lineStyle: { color: theme.value.border } }
  },
  yAxis: {
    type: 'category',
    // The most used subnet on top.
    inverse: true,
    data: props.subnets.map(subnet => subnet.cidrNotation),
    axisLabel: { color: theme.value.text },
    axisLine: { lineStyle: { color: theme.value.border } },
    axisTick: { show: false }
  },
  series: [
    {
      type: 'bar',
      barMaxWidth: 18,
      cursor: 'pointer',
      data: props.subnets.map(subnet => ({
        value: Number(subnet.utilization.toFixed(1)),
        itemStyle: { color: utilizationChartColor(subnet.utilization) }
      })),
      label: {
        show: true,
        position: 'right',
        color: theme.value.muted,
        formatter: '{c}%'
      }
    }
  ]
}))

// About 32px a bar, so ten subnets do not get squeezed and two do not float.
const height = computed(() => `${Math.max(160, props.subnets.length * 32 + 32)}px`)

const summary = computed(() => props.subnets
  .map(subnet => `${subnet.cidrNotation} ${formatUtilization(subnet.utilization)}`)
  .join(', '))

function openSubnet(event: ECElementEvent) {
  const subnet = props.subnets[event.dataIndex]

  if (subnet) {
    navigateTo(`/subnets/${subnet.id}`)
  }
}
</script>

<template>
  <div role="img" :style="{ height }" :aria-label="`Most used subnets: ${summary}`">
    <VChart
      :option="option"
      autoresize
      @click="openSubnet" />
  </div>
</template>
