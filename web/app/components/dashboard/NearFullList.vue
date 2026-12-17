<script setup lang="ts">
import type { DashboardSubnetUsage } from '~/types'

defineProps<{
  subnets: DashboardSubnetUsage[]
}>()

const { formatUtilization, utilizationColor, utilizationTextClass } = useUtilization()
</script>

<template>
  <p v-if="subnets.length === 0" class="flex items-center gap-2 text-sm text-muted">
    <UIcon name="i-lucide-circle-check" class="size-4 text-success" />
    No subnet above 75%.
  </p>

  <ul v-else class="divide-y divide-default">
    <li v-for="subnet in subnets" :key="subnet.id">
      <NuxtLink
        :to="`/subnets/${subnet.id}`"
        class="grid grid-cols-[1fr_auto] items-center gap-x-4 gap-y-1 py-2 hover:bg-elevated/50 sm:grid-cols-[minmax(0,1fr)_12rem_auto]">
        <div class="min-w-0">
          <p class="font-medium">{{ subnet.cidrNotation }}</p>
          <p class="truncate text-sm text-muted">{{ subnet.name }}</p>
        </div>

        <UProgress
          :model-value="subnet.utilization"
          :max="100"
          :color="utilizationColor(subnet.utilization)"
          size="sm"
          class="col-span-2 sm:col-span-1 sm:row-start-1 sm:col-start-2" />

        <div class="text-right sm:row-start-1 sm:col-start-3">
          <p class="font-semibold" :class="utilizationTextClass(subnet.utilization)">
            {{ formatUtilization(subnet.utilization) }}
          </p>
          <p class="text-xs text-muted">{{ subnet.availableIPs }} free</p>
        </div>
      </NuxtLink>
    </li>
  </ul>
</template>
