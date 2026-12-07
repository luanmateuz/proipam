<script setup lang="ts">
import type {
  NetworkSummaryResponse,
  Organization,
  SubnetSummaryResponse,
  SubnetsResponse
} from '~/types'

const api = useApi()

const route = useRoute()
const { getApiError } = useApiError()
const { formatUtilization, utilizationTextClass } = useUtilization()

const networkSummary = ref<NetworkSummaryResponse>()
const organization = ref<Organization>()
// The endpoint returns summaries ({ subnet, totalIPs, ... }), not bare subnets.
const subnets = ref<SubnetSummaryResponse[]>([])
const subnetsTotal = ref(0)
const loading = ref(false)
const loadingOrg = ref(false)
const loadingSubnets = ref(false)
const error = ref<string | null>(null)
const subnetsError = ref<string | null>(null)

// Subnets pagination
const subnetsPagination = ref({
  page: 1,
  limit: 10
})

// Computed properties for easier access
const network = computed(() => networkSummary.value?.network)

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

watch(() => subnetsPagination.value.page, () => {
  loadSubnets(Number(route.params.id))
})

watch(() => subnetsPagination.value.limit, () => {
  subnetsPagination.value.page = 1
  loadSubnets(Number(route.params.id))
})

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
  error.value = null

  try {
    const id = route.params.id

    const response = await api<NetworkSummaryResponse>(`/api/v1/networks/${id}`)

    networkSummary.value = response

    // Load organization data
    if (response.network.organizationId) {
      loadOrganization(response.network.organizationId)
    }

    // Load subnets
    loadSubnets(Number(id))
  } catch (err) {
    error.value = getApiError(err)?.message ?? 'Failed to load network data'
  } finally {
    loading.value = false
  }
}

async function loadOrganization(orgId: number) {
  loadingOrg.value = true

  try {
    const response = await api<Organization>(`/api/v1/organizations/${orgId}`)
    organization.value = response
  } catch {
    // The organization name is supplementary; the page still works without it.
    organization.value = undefined
  } finally {
    loadingOrg.value = false
  }
}

async function loadSubnets(networkId: number) {
  loadingSubnets.value = true
  subnetsError.value = null

  try {
    const { page, limit } = subnetsPagination.value
    const response = await api<SubnetsResponse>(
      `/api/v1/subnets?networkId=${networkId}&page=${page}&limit=${limit}`
    )
    subnets.value = response.subnets || []
    subnetsTotal.value = response.total || 0
  } catch (err) {
    subnets.value = []
    subnetsTotal.value = 0
    subnetsError.value = getApiError(err)?.message ?? 'Failed to load subnets'
  } finally {
    loadingSubnets.value = false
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
      <!-- Error message -->
      <UAlert
        v-if="error"
        color="error"
        variant="soft"
        class="mb-4">
        <template #title>
          <span class="font-semibold">Error loading network</span>
        </template>
        <template #description>
          <div class="space-y-2">
            <p>{{ error }}</p>
            <UButton
              color="error"
              variant="soft"
              size="sm"
              @click="loadNetworkData">
              <UIcon name="i-heroicons-arrow-path" class="mr-1" />
              Try Again
            </UButton>
          </div>
        </template>
      </UAlert>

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
                    Network Block
                  </p>

                  <p class="mt-1 text-xl font-semibold">
                    {{ network.network }}/{{ network.cidr }}
                  </p>

                  <p class="text-xs text-gray-400 mt-1">
                    {{ network.cidrNotation }}
                  </p>
                </div>

                <!-- Organization -->
                <div>
                  <p class="text-sm text-gray-500">
                    Organization
                  </p>

                  <div v-if="loadingOrg" class="mt-1">
                    <UIcon name="i-lucide-loader-circle" class="size-4 animate-spin" />
                  </div>

                  <div v-else-if="organization">
                    <p class="mt-1 text-xl font-semibold">
                      {{ organization.name }}
                    </p>
                    <p class="text-xs text-gray-400 mt-1">
                      Code: {{ organization.code }}
                    </p>
                  </div>

                  <p v-else class="mt-1 text-xl font-semibold text-gray-400">
                    N/A
                  </p>
                </div>

                <!-- Broadcast Address -->
                <div>
                  <p class="text-sm text-gray-500">
                    Broadcast Address
                  </p>

                  <p class="mt-1 text-xl font-semibold">
                    {{ network.broadcastAddress }}
                  </p>
                </div>

                <!-- Description -->
                <div class="md:col-span-2">
                  <p class="text-sm text-gray-500">
                    Description
                  </p>

                  <p class="mt-1 text-base">
                    {{ network.description || 'No description provided' }}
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

                <!-- Created At -->
                <div>
                  <p class="text-sm text-gray-500">
                    Created At
                  </p>

                  <p class="mt-1 text-base">
                    {{ formatDate(network.createdAt) }}
                  </p>
                </div>

                <!-- Updated At -->
                <div>
                  <p class="text-sm text-gray-500">
                    Updated At
                  </p>

                  <p class="mt-1 text-base">
                    {{ formatDate(network.updatedAt) }}
                  </p>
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
                    IP address allocation and utilization statistics.
                  </p>
                </div>
              </template>

              <div v-if="networkSummary" class="space-y-6">
                <!-- Statistics Grid -->
                <div class="grid md:grid-cols-4 gap-6">
                  <!-- Total IPs -->
                  <div>
                    <p class="text-sm text-gray-500">
                      Total IPs
                    </p>

                    <p class="text-2xl font-bold">
                      {{ networkSummary.totalIPs.toLocaleString() }}
                    </p>
                  </div>

                  <!-- Usable IPs -->
                  <div>
                    <p class="text-sm text-gray-500">
                      Usable IPs
                    </p>

                    <p class="text-2xl font-bold">
                      {{ networkSummary.usableIPs.toLocaleString() }}
                    </p>
                  </div>

                  <!-- Allocated -->
                  <div>
                    <p class="text-sm text-gray-500">
                      Allocated
                    </p>

                    <p class="text-2xl font-bold text-blue-600">
                      {{ networkSummary.allocatedIPs.toLocaleString() }}
                    </p>
                  </div>

                  <!-- Available -->
                  <div>
                    <p class="text-sm text-gray-500">
                      Available
                    </p>

                    <p class="text-2xl font-bold text-green-600">
                      {{ networkSummary.availableIPs.toLocaleString() }}
                    </p>
                  </div>
                </div>

                <!-- Utilization Progress Bar -->
                <div>
                  <div class="flex justify-between items-center mb-2">
                    <p class="text-sm font-medium text-gray-700">
                      Utilization
                    </p>
                    <p
                      class="text-sm font-bold"
                      :class="utilizationTextClass(networkSummary.utilization)">
                      {{ formatUtilization(networkSummary.utilization) }}
                    </p>
                  </div>

                  <div class="w-full bg-gray-200 rounded-full h-4 overflow-hidden">
                    <div
                      class="h-full rounded-full transition-all duration-300"
                      :class="{
                        'bg-green-500': networkSummary.utilization < 50,
                        'bg-yellow-500': networkSummary.utilization >= 50 && networkSummary.utilization < 80,
                        'bg-red-500': networkSummary.utilization >= 80
                      }"
                      :style="{ width: `${Math.min(networkSummary.utilization, 100)}%` }" />
                  </div>
                </div>

                <!-- Additional Info -->
                <div class="pt-4 border-t border-gray-200">
                  <div class="grid md:grid-cols-2 gap-4">
                    <div>
                      <p class="text-sm text-gray-500">
                        Subnet Count
                      </p>
                      <p class="text-lg font-semibold">
                        {{ networkSummary.subnetCount }}
                      </p>
                    </div>

                    <div>
                      <p class="text-sm text-gray-500">
                        Network Block
                      </p>
                      <p class="text-lg font-semibold">
                        {{ network?.network }}/{{ network?.cidr }}
                      </p>
                    </div>
                  </div>
                </div>
              </div>
            </UCard>
          </template>

          <!-- Subnets -->
          <template #subnets>
            <UCard class="mt-4">
              <template #header>
                <div class="flex items-center justify-between">
                  <div>
                    <h3 class="text-lg font-semibold">
                      Subnets
                    </h3>

                    <p class="text-sm text-gray-500 mt-1">
                      Subnets associated with this network block.
                    </p>
                  </div>

                  <UBadge v-if="!loadingSubnets && !subnetsError" color="neutral" variant="subtle">
                    {{ subnetsTotal }} {{ subnetsTotal === 1 ? 'subnet' : 'subnets' }}
                  </UBadge>
                </div>
              </template>

              <!-- Error loading subnets -->
              <UAlert
                v-if="subnetsError"
                color="error"
                variant="soft"
                class="mb-4">
                <template #title>
                  <span class="font-semibold">Error loading subnets</span>
                </template>
                <template #description>
                  <div class="space-y-2">
                    <p>{{ subnetsError }}</p>
                    <UButton
                      color="error"
                      variant="soft"
                      size="sm"
                      @click="loadSubnets(Number(route.params.id))">
                      <UIcon name="i-heroicons-arrow-path" class="mr-1" />
                      Try Again
                    </UButton>
                  </div>
                </template>
              </UAlert>

              <!-- Loading -->
              <div v-else-if="loadingSubnets" class="flex justify-center py-8">
                <UIcon name="i-lucide-loader-circle" class="size-6 animate-spin" />
              </div>

              <!-- Subnets Table -->
              <div v-else-if="subnets.length > 0">
                <div class="overflow-x-auto">
                  <table class="w-full">
                    <thead class="border-b border-gray-200">
                      <tr class="text-left">
                        <th class="pb-3 text-sm font-medium text-gray-500">
                          #
                        </th>
                        <th class="pb-3 text-sm font-medium text-gray-500">
                          Name
                        </th>
                        <th class="pb-3 text-sm font-medium text-gray-500">
                          Network
                        </th>
                        <th class="pb-3 text-sm font-medium text-gray-500">
                          VLAN ID
                        </th>
                        <th class="pb-3 text-sm font-medium text-gray-500">
                          Description
                        </th>
                        <th class="pb-3 text-sm font-medium text-gray-500">
                          Created At
                        </th>
                      </tr>
                    </thead>
                    <tbody>
                      <tr
                        v-for="summary in subnets"
                        :key="summary.subnet.id"
                        class="cursor-pointer border-b border-default transition-colors hover:bg-elevated/50"
                        @click="navigateTo(`/subnets/${summary.subnet.id}`)">
                        <td class="py-3 text-sm">
                          #{{ summary.subnet.id }}
                        </td>
                        <td class="py-3 text-sm font-medium">
                          {{ summary.subnet.name || 'Unnamed' }}
                        </td>
                        <td class="py-3 font-mono text-sm">
                          {{ summary.subnet.cidrNotation }}
                        </td>
                        <td class="py-3 text-sm">
                          <UBadge
                            v-if="summary.subnet.vlanId"
                            color="primary"
                            variant="subtle"
                            size="sm">
                            VLAN {{ summary.subnet.vlanId }}
                          </UBadge>
                          <span v-else class="text-muted">-</span>
                        </td>
                        <td class="py-3 text-sm text-muted">
                          {{ summary.subnet.description || '-' }}
                        </td>
                        <td class="py-3 text-sm text-muted">
                          {{ formatDate(summary.subnet.createdAt) }}
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>

                <!-- Pagination -->
                <div v-if="subnetsTotal > subnetsPagination.limit" class="flex items-center justify-between border-t border-gray-200 px-4 py-3 mt-4">
                  <div class="text-sm text-muted">
                    Showing {{ Math.min(((subnetsPagination.page - 1) * subnetsPagination.limit) + 1, subnetsTotal) }}
                    to {{ Math.min(subnetsPagination.page * subnetsPagination.limit, subnetsTotal) }}
                    of {{ subnetsTotal }} {{ subnetsTotal === 1 ? 'subnet' : 'subnets' }}
                  </div>

                  <UPagination
                    :page="subnetsPagination.page"
                    :items-per-page="subnetsPagination.limit"
                    :total="subnetsTotal" />
                    @update:page="(newPage: number) => (subnetsPagination.page == newPage)" />
                </div>
              </div>

              <!-- Empty state -->
              <div v-else class="py-12 text-center">
                <UIcon name="i-heroicons-queue-list" class="w-12 h-12 mx-auto text-gray-400 mb-3" />
                <p class="text-gray-500 font-medium">
                  No subnets found
                </p>
                <p class="text-sm text-gray-400 mt-1">
                  This network doesn't have any subnets yet.
                </p>
              </div>
            </UCard>
          </template>
        </UTabs>
      </div>

      <!-- Not found -->
      <div v-else class="py-12 text-center">
        <UIcon name="i-heroicons-exclamation-triangle" class="w-16 h-16 mx-auto text-gray-400 mb-4" />
        <p class="text-xl font-semibold text-gray-700">
          Network not found
        </p>
        <p class="text-sm text-gray-500 mt-2">
          The network you're looking for doesn't exist or has been deleted.
        </p>
        <UButton
          to="/networks"
          class="mt-4"
          variant="outline"
          color="neutral">
          Back to Networks
        </UButton>
      </div>
    </template>
  </UDashboardPanel>
</template>
