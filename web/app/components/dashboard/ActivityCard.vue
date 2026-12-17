<script setup lang="ts">
import type { DashboardActivity } from '~/types'

const props = defineProps<{
  activity: DashboardActivity
}>()

const { theme, tooltip } = useChartTheme()

// The API sends YYYY-MM-DD in the time zone of the server. Read as a local date, so the
// label does not move a day back west of UTC.
function dayLabel(date: string): string {
  const [year, month, day] = date.split('-').map(Number)

  return new Date(year ?? 1970, (month ?? 1) - 1, day ?? 1)
    .toLocaleDateString('en-US', { month: 'short', day: 'numeric' })
}

const totalEvents = computed(() => props.activity.perDay.reduce((sum, day) => sum + day.count, 0))

const option = computed<ECOption>(() => ({
  backgroundColor: 'transparent',
  grid: { left: 8, right: 16, top: 16, bottom: 8, containLabel: true },
  tooltip: {
    ...tooltip.value,
    trigger: 'axis',
    formatter: '{b0}: {c0} events'
  },
  xAxis: {
    type: 'category',
    boundaryGap: false,
    data: props.activity.perDay.map(day => dayLabel(day.date)),
    axisLabel: { color: theme.value.muted },
    axisLine: { lineStyle: { color: theme.value.border } },
    axisTick: { show: false }
  },
  yAxis: {
    type: 'value',
    minInterval: 1,
    axisLabel: { color: theme.value.muted },
    splitLine: { lineStyle: { color: theme.value.border } }
  },
  series: [
    {
      type: 'line',
      data: props.activity.perDay.map(day => day.count),
      showSymbol: false,
      lineStyle: { color: theme.value.primary, width: 2 },
      itemStyle: { color: theme.value.primary },
      areaStyle: { color: theme.value.primary, opacity: 0.15 }
    }
  ]
}))

function formatDate(date: string): string {
  return new Date(date).toLocaleString()
}
</script>

<template>
  <div class="space-y-6">
    <div role="img" class="h-44" :aria-label="`${totalEvents} audit events in the last 30 days`">
      <VChart :option="option" autoresize />
    </div>

    <div class="space-y-2">
      <h4 class="text-sm font-medium">Latest events</h4>

      <p v-if="activity.recent.length === 0" class="text-sm text-muted">No activity yet.</p>

      <ul v-else class="divide-y divide-default">
        <li v-for="event in activity.recent" :key="event.id">
          <NuxtLink
            :to="{ path: '/audit', query: { event: event.id } }"
            class="flex flex-wrap items-center justify-between gap-x-3 gap-y-1 py-2 hover:bg-elevated/50">
            <span class="flex min-w-0 items-center gap-2">
              <UBadge
                :color="auditActionColor(event.action)"
                variant="subtle"
                size="sm"
                :label="auditActionLabel(event.action)" />

              <span class="text-sm">
                {{ auditResourceLabel(event.resourceType) }}
                <span class="font-mono text-muted">#{{ event.resourceId }}</span>
              </span>
            </span>

            <span class="text-xs text-muted">{{ event.actor }}, {{ formatDate(event.occurredAt) }}</span>
          </NuxtLink>
        </li>
      </ul>
    </div>
  </div>
</template>
