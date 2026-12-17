<script setup lang="ts">
import type { DashboardDiscovery } from '~/types'

const props = defineProps<{
  discovery: DashboardDiscovery
}>()

// Long lists would push the rest of the dashboard down.
const visibleLimit = 8

const unmanagedSubnets = computed(() => props.discovery.unmanagedSubnets.slice(0, visibleLimit))
const staleSubnets = computed(() => props.discovery.staleSubnets.slice(0, visibleLimit))

const hiddenUnmanaged = computed(() => props.discovery.unmanagedSubnets.length - unmanagedSubnets.value.length)
const hiddenStale = computed(() => props.discovery.staleSubnets.length - staleSubnets.value.length)

function lastSweepLabel(lastSweepAt: string | null): string {
  if (!lastSweepAt) {
    return 'Never swept'
  }

  const date = new Date(lastSweepAt)
  const days = Math.floor((Date.now() - date.getTime()) / 86_400_000)

  return `${date.toLocaleDateString()} (${days} days ago)`
}
</script>

<template>
  <div class="space-y-6">
    <UAlert
      v-if="!discovery.enabled"
      color="neutral"
      variant="subtle"
      icon="i-lucide-radio-tower"
      title="Discovery is disabled."
      description="Set discovery.enabled in the configuration to sweep the subnets. Results of earlier sweeps are still counted." />

    <div class="space-y-2">
      <div class="flex items-baseline justify-between gap-2">
        <h4 class="text-sm font-medium">Unmanaged addresses</h4>
        <p class="text-2xl font-semibold" :class="discovery.unmanaged > 0 ? 'text-error' : ''">
          {{ discovery.unmanaged }}
        </p>
      </div>

      <p class="text-xs text-muted">Addresses that answered the last sweep and have no allocation.</p>

      <p v-if="discovery.unmanagedSubnets.length === 0" class="flex items-center gap-2 text-sm text-muted">
        <UIcon name="i-lucide-circle-check" class="size-4 text-success" />
        Every address that answered is allocated.
      </p>

      <ul v-else class="divide-y divide-default">
        <li v-for="subnet in unmanagedSubnets" :key="subnet.id">
          <NuxtLink :to="`/subnets/${subnet.id}`" class="flex items-center justify-between gap-3 py-2 hover:bg-elevated/50">
            <span class="min-w-0">
              <span class="font-medium">{{ subnet.cidrNotation }}</span>
              <span class="ml-2 truncate text-sm text-muted">{{ subnet.name }}</span>
            </span>

            <UBadge color="error" variant="subtle" :label="`${subnet.unmanaged} unmanaged`" />
          </NuxtLink>
        </li>
      </ul>

      <p v-if="hiddenUnmanaged > 0" class="text-xs text-muted">and {{ hiddenUnmanaged }} more subnets.</p>
    </div>

    <div v-if="discovery.enabled" class="space-y-2">
      <div class="flex items-baseline justify-between gap-2">
        <h4 class="text-sm font-medium">Sweeps out of date</h4>
        <p class="text-2xl font-semibold" :class="discovery.staleSubnets.length > 0 ? 'text-warning' : ''">
          {{ discovery.staleSubnets.length }}
        </p>
      </div>

      <p class="text-xs text-muted">Subnets never swept or last swept more than 7 days ago.</p>

      <p v-if="discovery.staleSubnets.length === 0" class="flex items-center gap-2 text-sm text-muted">
        <UIcon name="i-lucide-circle-check" class="size-4 text-success" />
        Every subnet was swept in the last 7 days.
      </p>

      <ul v-else class="divide-y divide-default">
        <li v-for="subnet in staleSubnets" :key="subnet.id">
          <NuxtLink :to="`/subnets/${subnet.id}`" class="flex items-center justify-between gap-3 py-2 hover:bg-elevated/50">
            <span class="min-w-0">
              <span class="font-medium">{{ subnet.cidrNotation }}</span>
              <span class="ml-2 truncate text-sm text-muted">{{ subnet.name }}</span>
            </span>

            <span class="shrink-0 text-sm" :class="subnet.lastSweepAt ? 'text-muted' : 'text-warning'">
              {{ lastSweepLabel(subnet.lastSweepAt) }}
            </span>
          </NuxtLink>
        </li>
      </ul>

      <p v-if="hiddenStale > 0" class="text-xs text-muted">and {{ hiddenStale }} more subnets.</p>
    </div>
  </div>
</template>
