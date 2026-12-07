<script setup lang="ts">
import type { DashboardTotals } from '~/types'

const props = defineProps<{
  totals: DashboardTotals
}>()

const { formatUtilization, utilizationColor, utilizationTextClass } = useUtilization()

const formatNumber = (value: number) => value.toLocaleString('en-US')

const counters = computed(() => [
  {
    label: 'Organizations',
    value: props.totals.organizations,
    icon: 'i-heroicons-building-office',
    to: '/organizations'
  },
  {
    label: 'Network blocks',
    value: props.totals.networks,
    icon: 'i-lucide-network',
    to: '/networks'
  },
  {
    label: 'Subnets',
    value: props.totals.subnets,
    icon: 'i-heroicons-queue-list',
    to: '/subnets'
  },
  {
    label: 'IP allocations',
    value: props.totals.allocations,
    icon: 'i-heroicons-arrows-right-left',
    to: '/ips'
  }
])
</script>

<template>
  <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-5">
    <NuxtLink
      v-for="counter in counters"
      :key="counter.to"
      :to="counter.to"
      class="block focus-visible:outline-2 focus-visible:outline-primary">
      <UCard class="h-full transition-colors hover:bg-elevated/50">
        <div class="flex items-center justify-between gap-3">
          <div>
            <p class="text-sm text-muted">{{ counter.label }}</p>
            <p class="text-2xl font-semibold">{{ formatNumber(counter.value) }}</p>
          </div>

          <UIcon :name="counter.icon" class="size-8 text-primary" />
        </div>
      </UCard>
    </NuxtLink>

    <NuxtLink
      to="/subnets"
      class="block focus-visible:outline-2 focus-visible:outline-primary sm:col-span-2 xl:col-span-1">
      <UCard class="h-full transition-colors hover:bg-elevated/50">
        <div class="space-y-2">
          <div class="flex items-center justify-between gap-3">
            <p class="text-sm text-muted">Overall utilization</p>
            <UIcon name="i-lucide-gauge" class="size-6 text-muted" />
          </div>

          <p class="text-2xl font-semibold" :class="utilizationTextClass(totals.utilization)">
            {{ formatUtilization(totals.utilization) }}
          </p>

          <UProgress
            :model-value="totals.utilization"
            :max="100"
            :color="utilizationColor(totals.utilization)"
            size="sm" />

          <p class="text-xs text-muted">
            {{ formatNumber(totals.allocations) }} of {{ formatNumber(totals.usableIPs) }} usable addresses
          </p>
        </div>
      </UCard>
    </NuxtLink>
  </div>
</template>
