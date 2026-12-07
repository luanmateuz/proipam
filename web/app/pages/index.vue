<script setup lang="ts">
import type { DashboardResponse } from '~/types'

const api = useApi()
const { getApiError } = useApiError()

const dashboard = ref<DashboardResponse | null>(null)
const loading = ref(false)
const errorMessage = ref<string | null>(null)

onMounted(loadDashboard)

async function loadDashboard() {
  loading.value = true
  errorMessage.value = null

  try {
    dashboard.value = await api<DashboardResponse>('/api/v1/dashboard')
  } catch (error) {
    // No old numbers next to the error.
    dashboard.value = null
    errorMessage.value = getApiError(error)?.message ?? 'The dashboard could not be loaded.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <UDashboardPanel id="dashboard">
    <template #header>
      <UDashboardNavbar title="Dashboard">
        <template #leading>
          <UDashboardSidebarCollapse />
        </template>

        <template #right>
          <UButton
            label="Refresh"
            color="neutral"
            variant="ghost"
            icon="i-heroicons-arrow-path"
            :loading="loading"
            @click="loadDashboard" />
        </template>
      </UDashboardNavbar>
    </template>

    <template #body>
      <UAlert
        v-if="errorMessage"
        color="error"
        variant="soft"
        icon="i-lucide-circle-alert">
        <template #title>
          <span class="font-semibold">Error loading the dashboard</span>
        </template>

        <template #description>
          <div class="space-y-2">
            <p>{{ errorMessage }}</p>

            <UButton
              color="error"
              variant="soft"
              size="sm"
              icon="i-heroicons-arrow-path"
              label="Try again"
              @click="loadDashboard" />
          </div>
        </template>
      </UAlert>

      <!-- The first load. A refresh keeps the current numbers on screen. -->
      <div v-else-if="loading && !dashboard" class="grid gap-4 sm:grid-cols-2 xl:grid-cols-5">
        <USkeleton v-for="index in 5" :key="index" class="h-28" />
      </div>

      <div v-else-if="dashboard" class="space-y-6">
        <DashboardKpiCards :totals="dashboard.totals" />

        <UCard v-if="dashboard.totals.subnets === 0">
          <div class="flex flex-col items-center gap-3 py-8 text-center">
            <UIcon name="i-heroicons-queue-list" class="size-10 text-muted" />
            <p class="text-muted">No subnets yet. Capacity, discovery and the block map appear once there are subnets.</p>
            <UButton to="/subnets" label="Go to subnets" icon="i-lucide-plus" />
          </div>
        </UCard>

        <template v-else>
          <section class="grid gap-6 lg:grid-cols-3" aria-label="Capacity">
            <UCard class="lg:col-span-2">
              <template #header>
                <h3 class="font-semibold">Most used subnets</h3>
                <p class="text-sm text-muted">The 10 subnets with the highest utilization. Click a bar to open the subnet.</p>
              </template>

              <DashboardTopSubnetsChart :subnets="dashboard.capacity.topSubnets" />
            </UCard>

            <UCard>
              <template #header>
                <h3 class="font-semibold">Address allocation</h3>
                <p class="text-sm text-muted">Usable addresses of every subnet.</p>
              </template>

              <DashboardAllocationDonut :totals="dashboard.totals" />
            </UCard>
          </section>

          <UCard>
            <template #header>
              <div class="flex items-center justify-between gap-2">
                <div>
                  <h3 class="font-semibold">Nearly full subnets</h3>
                  <p class="text-sm text-muted">Subnets at 75% or more.</p>
                </div>

                <UBadge
                  v-if="dashboard.capacity.nearFull.length > 0"
                  color="warning"
                  variant="subtle"
                  :label="String(dashboard.capacity.nearFull.length)" />
              </div>
            </template>

            <DashboardNearFullList :subnets="dashboard.capacity.nearFull" />
          </UCard>
        </template>

        <section class="grid gap-6 lg:grid-cols-2" aria-label="Discovery and activity">
          <UCard v-if="dashboard.totals.subnets > 0">
            <template #header>
              <h3 class="font-semibold">Discovery</h3>
              <p class="text-sm text-muted">What the sweeps found outside the inventory.</p>
            </template>

            <DashboardDiscoveryCard :discovery="dashboard.discovery" />
          </UCard>

          <UCard :class="dashboard.totals.subnets === 0 ? 'lg:col-span-2' : ''">
            <template #header>
              <div class="flex items-center justify-between gap-2">
                <div>
                  <h3 class="font-semibold">Activity</h3>
                  <p class="text-sm text-muted">Audit events of the last 30 days.</p>
                </div>

                <UButton
                  to="/audit"
                  label="View all"
                  color="neutral"
                  variant="ghost"
                  size="sm"
                  trailing-icon="i-lucide-arrow-right" />
              </div>
            </template>

            <DashboardActivityCard :activity="dashboard.activity" />
          </UCard>
        </section>
      </div>
    </template>
  </UDashboardPanel>
</template>
