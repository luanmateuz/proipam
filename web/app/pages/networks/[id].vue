<script setup lang="ts">
import type { NetworkResponse } from '~/types'

// IP Utilization Progress

const route = useRoute()

const network = ref<NetworkResponse>()
const loading = ref(false)

// Tabs
const tabs = [
  {
    label: 'Summary',
    icon: 'i-heroicons-information-circle',
    slot: 'summary'
  },
  {
    label: 'IP Utilization',
    icon: 'i-heroicons-chart-bar',
    slot: 'ip-utilization'
  },
  {
    label: 'Subnets',
    icon: 'i-heroicons-queue-list',
    slot: 'subnets'
  }
]

onMounted(() => {
  loadNetworkData()
})

function formatDate(dateString: string) {
  if (!dateString) {
    return 'N/A'
  }

  return new Date(dateString).toLocaleString()
}

async function loadNetworkData() {
  loading.value = true

  try {
    const id = route.params.id

    const response = await $fetch<NetworkResponse>(`/app/v1/networks/${id}`)

    network.value = response
  } catch (error) {
    console.error('Failed to load network:', error)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <UDashboardPanel id="networks">
    <!-- Header -->
    <template #header>
      <UDashboardNavbar title="Networks">
        <template #leading>
          <UDashboardSidebarCollapse />
        </template>
      </UDashboardNavbar>
    </template>

    <!-- Body -->
    <template #body>
      <!-- Loading -->
      <div v-if="loading" class="flex items-center justify-center h-64">
        <UIcon name="i-heroicons-arrow-path" class="w-8 h-8 animate-spin" />
      </div>

      <!-- Network -->
      <div v-else-if="network">
        <!-- Options -->
        <div class="flex w-full justify-between gap-2 mb-4">
          <!-- Back -->
          <UButton
to="/networks"
icon="i-heroicons-arrow-left"
variant="outline"
color="neutral"
            class="rounded-none" />

          <!-- Actions -->
          <div>
            <NetworksUpdateModal :network="network" @updated="loadNetworkData" />

            <NetworksDeleteModal :net="network.network" />
          </div>
        </div>

        <!-- Network Information -->
        <UCard class="mb-6">
          <template #header>
            <div class="flex items-center justify-between">
              <h3 class="text-lg font-semibold">
                Network Block Information
              </h3>
            </div>
          </template>

          <div class="grid md:grid-cols-2 gap-6">
            <!-- Network -->
            <div>
              <label class="text-sm font-medium text-gray-500 dark:text-gray-400">
                Network
              </label>

              <p class="mt-1 text-base">
                {{ network.network }}
              </p>
            </div>

            <!-- CIDR -->
            <div>
              <label class="text-sm font-medium text-gray-500 dark:text-gray-400">
                CIDR
              </label>

              <p class="mt-1 text-base">
                {{ network.cidrNotation }}
              </p>
            </div>

            <!-- Organization -->
            <div>
              <label class="text-sm font-medium text-gray-500 dark:text-gray-400">
                Organization
              </label>

              <p class="mt-1 text-base">
                <ULink raw :to="`/organizations/${network.organizationId}`" class="text-primary hover:underline">
                  Org. ID [{{ network.organizationId }}]
                </ULink>
              </p>
            </div>

            <!-- Network / Broadcast -->
            <div>
              <label class="text-sm font-medium text-gray-500 dark:text-gray-400">
                Network/Broadcast
              </label>

              <p class="mt-1 text-base">
                {{ network.network }} / {{ network.broadcastAddress }}
              </p>
            </div>

            <!-- Description -->
            <div class="md:col-span-2">
              <label class="text-sm font-medium text-gray-500 dark:text-gray-400">
                Description
              </label>

              <p class="mt-1 text-base">
                {{ network.description || 'No description' }}
              </p>
            </div>

            <!-- Tags -->
            <div class="md:col-span-2">
              <label class="text-sm font-medium text-gray-500 dark:text-gray-400">
                Tags
              </label>

              <div class="mt-1 flex flex-wrap gap-2">
                <UBadge
v-for="tag in network.tags"
:key="tag"
icon="i-heroicons-tag"
color="primary"
size="md"
                  variant="subtle">
                  {{ tag }}
                </UBadge>

                <span v-if="!network.tags || network.tags.length === 0" class="text-sm text-gray-400">
                  No tags
                </span>
              </div>
            </div>

            <!-- Created -->
            <div>
              <label class="text-sm font-medium text-gray-500 dark:text-gray-400">
                Created At
              </label>

              <p class="mt-1 text-base">
                {{ formatDate(network.createdAt) }}
              </p>
            </div>

            <!-- Updated -->
            <div>
              <label class="text-sm font-medium text-gray-500 dark:text-gray-400">
                Updated At
              </label>

              <p class="mt-1 text-base">
                {{ formatDate(network.updatedAt) }}
              </p>
            </div>
          </div>
        </UCard>

        <!-- Tabs -->
        <UTabs :items="tabs" variant="link" class="w-full">
          <!-- Summary -->
          <template #summary>
            <UCard class="mt-4">
              <template #header>
                <div>
                  <h3 class="text-lg font-semibold">
                    Summary
                  </h3>

                  <p class="text-sm text-gray-500 mt-1">
                    Overview of this network block.
                  </p>
                </div>
              </template>

              <div class="grid md:grid-cols-3 gap-6">
                <!-- Network -->
                <div>
                  <p class="text-sm text-gray-500">
                    Network
                  </p>

                  <p class="mt-1 text-xl font-semibold">
                    {{ network.network }}/{{ network.cidr }}
                  </p>
                </div>

                <!-- Organization -->
                <div>
                  <p class="text-sm text-gray-500">
                    Organization
                  </p>

                  <p class="mt-1 text-xl font-semibold">
                    Org. Name
                  </p>
                </div>

                <!-- Tags -->
                <div>
                  <p class="text-sm text-gray-500">
                    Tags
                  </p>

                  <div class="mt-1 flex flex-wrap gap-1">
                    <UBadge
v-for="tag in network.tags"
:key="tag"
icon="i-heroicons-tag"
color="primary"
size="sm"
                      variant="subtle">
                      {{ tag }}
                    </UBadge>

                    <span v-if="!network.tags || network.tags.length === 0" class="text-sm text-gray-400">
                      No tags
                    </span>
                  </div>
                </div>
              </div>
            </UCard>
          </template>

          <!-- IP Address Utilization -->
          <template #ip-utilization>
            <UCard class="mt-4">
              <template #header>
                <div>
                  <h3 class="text-lg font-semibold">
                    IP Address Utilization
                  </h3>

                  <p class="text-sm text-gray-500 mt-1">
                    IP address allocation and utilization.
                  </p>
                </div>
              </template>

              <div class="grid md:grid-cols-3 gap-6">
                <!-- Allocated -->
                <div>
                  <p class="text-sm text-gray-500">
                    Allocated
                  </p>

                  <p class="text-2xl font-bold">
                    128
                  </p>
                </div>

                <!-- Available -->
                <div>
                  <p class="text-sm text-gray-500">
                    Available
                  </p>

                  <p class="text-2xl font-bold">
                    126
                  </p>
                </div>

                <!-- Utilization -->
                <div>
                  <p class="text-sm text-gray-500">
                    Utilization
                  </p>

                  <p class="text-2xl font-bold">
                    12%
                  </p>
                </div>

                <!-- IP Utilization Progress -->
                <!-- TODO: progress bar with % -->
              </div>
            </UCard>
          </template>

          <!-- Subnets -->
          <template #subnets>
            <UCard class="mt-4">
              <template #header>
                <div>
                  <h3 class="text-lg font-semibold">
                    Subnets
                  </h3>

                  <p class="text-sm text-gray-500 mt-1">
                    Subnets associated with this network.
                  </p>
                </div>
              </template>

              <div class="py-8 text-center text-gray-500">
                No subnets found.
              </div>
            </UCard>
          </template>
        </UTabs>
      </div>

      <!-- Not found -->
      <div v-else class="py-12 text-center text-gray-500">
        Network not found.
      </div>
    </template>
  </UDashboardPanel>
</template>
