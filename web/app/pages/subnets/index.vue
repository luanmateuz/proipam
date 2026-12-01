<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import type { SubnetSummaryResponse, SubnetsResponse } from '~/types'

const api = useApi()

const { getApiError } = useApiError()
const { formatUtilization, utilizationColor } = useUtilization()

// Data
const subnets = ref<SubnetSummaryResponse[]>([])
const total = ref(0)

// Loading
const loading = ref(false)
const errorMessage = ref<string | null>(null)

// Filters
const searchText = ref('')

// Pagination
const pagination = ref({
  page: 1,
  limit: 10
})

watch(() => pagination.value.page, () => {
  loadData()
})

watch(() => pagination.value.limit, () => {
  pagination.value.page = 1
  loadData()
})

// Narrows the current page only, since pagination is server-side.
const visibleSubnets = computed(() => {
  const search = searchText.value.trim().toLowerCase()

  if (!search) {
    return subnets.value
  }

  return subnets.value.filter((summary) => {
    const subnet = summary.subnet

    return (
      subnet.name?.toLowerCase().includes(search)
      || subnet.cidrNotation?.toLowerCase().includes(search)
      || subnet.description?.toLowerCase().includes(search)
      || subnet.vlanId?.toString().includes(search)
    )
  })
})

const columns: TableColumn<SubnetSummaryResponse>[] = [
  { id: 'id', header: '#' },
  { id: 'subnet', header: 'Subnet' },
  { id: 'description', header: 'Description' },
  { id: 'vlanId', header: 'VLAN' },
  { id: 'utilization', header: 'Utilization' },
  { id: 'stats', header: 'IPs' }
]

function handleRowSelect(
  _event: Event,
  row: { original: SubnetSummaryResponse }
) {
  navigateTo(`/subnets/${row.original.subnet.id}`)
}

onMounted(() => {
  loadData()
})

async function loadData() {
  loading.value = true
  errorMessage.value = null

  try {
    const { page, limit } = pagination.value

    const response = await api<SubnetsResponse>(
      `/api/v1/subnets?page=${page}&limit=${limit}`
    )

    subnets.value = response.subnets || []
    total.value = response.total || 0
  } catch (error) {
    subnets.value = []
    total.value = 0
    errorMessage.value = getApiError(error)?.message ?? 'Failed to load subnets'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <UDashboardPanel id="subnets">
    <!-- Header -->
    <template #header>
      <UDashboardNavbar title="Subnets">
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
            @click="loadData" />
        </template>
      </UDashboardNavbar>
    </template>

    <!-- Body -->
    <template #body>
      <!-- Filters -->
      <div class="mb-4 flex flex-wrap items-center justify-between gap-2">
        <UInput
          v-model="searchText"
          class="min-w-[320px] flex-1"
          icon="i-heroicons-magnifying-glass"
          placeholder="Filter this page by name, CIDR, VLAN..." />

        <SubnetsAddModal class="ml-auto" @created="loadData" />
      </div>

      <!-- Error -->
      <UAlert
        v-if="errorMessage"
        color="error"
        variant="soft"
        class="mb-4">
        <template #title>
          <span class="font-semibold">Error loading subnets</span>
        </template>

        <template #description>
          <div class="space-y-2">
            <p>{{ errorMessage }}</p>

            <UButton
              color="error"
              variant="soft"
              size="sm"
              icon="i-heroicons-arrow-path"
              label="Try Again"
              @click="loadData" />
          </div>
        </template>
      </UAlert>

      <!-- Subnets -->
      <div v-if="loading || subnets.length > 0">
        <UCard
          :ui="{ body: 'p-0 sm:p-0' }"
          class="overflow-hidden border-default">
          <UTable
            :data="visibleSubnets"
            :columns="columns"
            :loading="loading"
            empty="No subnets match your search."
            class="w-full"
            @select="handleRowSelect">
            <template #id-cell="{ row }">
              #{{ row.original.subnet.id }}
            </template>

            <template #subnet-cell="{ row }">
              <div>
                <p class="font-mono font-medium">
                  {{ row.original.subnet.cidrNotation }}
                </p>
                <p class="text-sm text-muted">
                  {{ row.original.subnet.name || 'Unnamed' }}
                </p>
              </div>
            </template>

            <template #description-cell="{ row }">
              <span class="text-sm">
                {{ row.original.subnet.description || '-' }}
              </span>
            </template>

            <template #vlanId-cell="{ row }">
              <UBadge
                v-if="row.original.subnet.vlanId != null"
                color="secondary"
                variant="subtle"
                size="sm">
                VLAN {{ row.original.subnet.vlanId }}
              </UBadge>
              <span v-else>-</span>
            </template>

            <template #utilization-cell="{ row }">
              <UBadge
                :color="utilizationColor(row.original.utilization)"
                variant="subtle"
                size="sm">
                {{ formatUtilization(row.original.utilization) }}
              </UBadge>
            </template>

            <template #stats-cell="{ row }">
              <div class="text-sm">
                <p class="font-medium">
                  {{ row.original.allocatedIPs }} / {{ row.original.usableIPs }}
                </p>
                <p class="text-xs text-muted">
                  {{ row.original.availableIPs }} available
                </p>
              </div>
            </template>
          </UTable>

          <!-- Pagination -->
          <div
            v-if="total > pagination.limit"
            class="flex items-center justify-between border-t border-default px-4 py-3">
            <div class="text-sm text-muted">
              Showing {{ Math.min(((pagination.page - 1) * pagination.limit) + 1, total) }}
              to {{ Math.min(pagination.page * pagination.limit, total) }}
              of {{ total }} {{ total === 1 ? 'subnet' : 'subnets' }}
            </div>

            <UPagination
              :page="pagination.page"
              :items-per-page="pagination.limit"
              :total="total"
              @update:page="(newPage: number) => (pagination.page = newPage)" />
          </div>
        </UCard>

        <p
          v-if="searchText.trim() && !loading"
          class="mt-2 text-sm text-muted">
          Showing {{ visibleSubnets.length }} of {{ subnets.length }} subnets on this page.
          <UButton
            variant="link"
            color="neutral"
            size="sm"
            label="Clear search"
            @click="searchText = ''" />
        </p>
      </div>

      <!-- Empty state -->
      <div v-else-if="!errorMessage" class="py-16 text-center">
        <UIcon
          name="i-heroicons-queue-list"
          class="mx-auto mb-4 size-16 text-muted" />

        <p class="text-xl font-semibold">
          No subnets found
        </p>

        <p class="mt-2 mb-4 text-sm text-muted">
          Get started by creating your first subnet.
        </p>

        <SubnetsAddModal @created="loadData" />
      </div>
    </template>
  </UDashboardPanel>
</template>
