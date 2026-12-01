<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import type {
  AllocationStatus,
  IPAllocationSummary,
  IPAllocationsResponse,
  SubnetsResponse
} from '~/types'

const api = useApi()

const route = useRoute()
const { getApiError } = useApiError()

// Data
const allocations = ref<IPAllocationSummary[]>([])
const subnets = ref<{ id: number, label: string }[]>([])
const total = ref(0)

// Loading
const loading = ref(false)
const errorMessage = ref<string | null>(null)

const subnetFilter = ref<number | undefined>(
  route.query.subnetId ? Number(route.query.subnetId) : undefined
)
const searchText = ref('')
const statusFilter = ref<AllocationStatus | 'all'>('all')

// Pagination
const pagination = ref({
  page: 1,
  limit: 10
})

const statusFilterItems = [
  { value: 'all', label: 'All statuses' },
  { value: 'assigned', label: 'Assigned' },
  { value: 'reserved', label: 'Reserved' }
]

const subnetFilterItems = computed(() => [
  { id: undefined, label: 'All subnets' },
  ...subnets.value
])

const hasActiveFilters = computed(
  () => searchText.value.trim() !== '' || statusFilter.value !== 'all'
)

const visibleAllocations = computed(() => {
  let filtered = allocations.value

  if (statusFilter.value !== 'all') {
    filtered = filtered.filter(
      summary => summary.allocation.status === statusFilter.value
    )
  }

  const search = searchText.value.trim().toLowerCase()

  if (search) {
    filtered = filtered.filter((summary) => {
      const allocation = summary.allocation

      return (
        allocation.ipAddress.toLowerCase().includes(search)
        || allocation.hostname?.toLowerCase().includes(search)
        || allocation.macAddress?.toLowerCase().includes(search)
        || allocation.note?.toLowerCase().includes(search)
        || summary.subnet?.cidrNotation?.toLowerCase().includes(search)
      )
    })
  }

  return filtered
})

const columns: TableColumn<IPAllocationSummary>[] = [
  { id: 'ipAddress', header: 'IP Address' },
  { id: 'subnet', header: 'Subnet' },
  { id: 'status', header: 'Status' },
  { id: 'macAddress', header: 'MAC Address' },
  { id: 'note', header: 'Note' },
  { id: 'actions', header: '' }
]

function statusColor(status: AllocationStatus) {
  return status === 'assigned' ? 'success' : 'warning'
}

function clearFilters() {
  searchText.value = ''
  statusFilter.value = 'all'
}

function goToDetail(id: number) {
  navigateTo(`/ips/${id}`)
}

function handleRowSelect(_event: Event, row: { original: IPAllocationSummary }) {
  goToDetail(row.original.allocation.id)
}

watch(() => pagination.value.page, () => {
  loadAllocations()
})

watch(subnetFilter, () => {
  pagination.value.page = 1
  loadAllocations()
})

onMounted(() => {
  loadSubnets()
  loadAllocations()
})

async function loadSubnets() {
  try {
    const response = await api<SubnetsResponse>(
      '/api/v1/subnets?page=1&limit=100'
    )

    subnets.value = (response.subnets || []).map(summary => ({
      id: summary.subnet.id,
      label: `${summary.subnet.cidrNotation} - ${summary.subnet.name || 'Unnamed'}`
    }))
  } catch (error) {
    errorMessage.value = getApiError(error)?.message ?? null
  }
}

async function loadAllocations() {
  loading.value = true
  errorMessage.value = null

  try {
    const { page, limit } = pagination.value

    const query = new URLSearchParams({
      page: String(page),
      limit: String(limit)
    })

    if (subnetFilter.value != null) {
      query.set('subnetId', String(subnetFilter.value))
    }

    const response = await api<IPAllocationsResponse>(
      `/api/v1/ips?${query.toString()}`
    )

    allocations.value = response.allocations || []
    total.value = response.total || 0
  } catch (error) {
    allocations.value = []
    total.value = 0
    errorMessage.value
      = getApiError(error)?.message ?? 'Failed to load IP allocations'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <UDashboardPanel id="ips">
    <!-- Header -->
    <template #header>
      <UDashboardNavbar title="IP Allocations">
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
            @click="loadAllocations" />
        </template>
      </UDashboardNavbar>
    </template>

    <!-- Body -->
    <template #body>
      <!-- Filters -->
      <div class="mb-4 flex flex-wrap items-center gap-2">
        <UInput
          v-model="searchText"
          class="min-w-[260px] flex-1"
          icon="i-heroicons-magnifying-glass"
          placeholder="Filter this page by IP, hostname, MAC..." />

        <USelectMenu
          v-model="subnetFilter"
          :items="subnetFilterItems"
          label-key="label"
          value-key="id"
          placeholder="All subnets"
          class="w-full sm:w-[280px]"
          searchable />

        <USelectMenu
          v-model="statusFilter"
          :items="statusFilterItems"
          label-key="label"
          value-key="value"
          class="w-full sm:w-[170px]" />

        <IpsAddModal
          class="ml-auto"
          :subnet-id="subnetFilter"
          @created="loadAllocations" />
      </div>

      <!-- Error -->
      <UAlert
        v-if="errorMessage"
        color="error"
        variant="soft"
        class="mb-4">
        <template #title>
          <span class="font-semibold">Error loading IP allocations</span>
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
              @click="loadAllocations" />
          </div>
        </template>
      </UAlert>

      <!-- Allocations -->
      <div v-if="loading || allocations.length > 0">
        <UCard
          :ui="{ body: 'p-0 sm:p-0' }"
          class="overflow-hidden border-default">
          <UTable
            :data="visibleAllocations"
            :columns="columns"
            :loading="loading"
            empty="No allocations match your filters."
            class="w-full"
            @select="handleRowSelect">
            <template #ipAddress-cell="{ row }">
              <div>
                <p class="font-mono font-medium">
                  {{ row.original.allocation.ipAddress }}
                </p>
                <p class="text-sm text-muted">
                  {{ row.original.allocation.hostname || 'No hostname' }}
                </p>
              </div>
            </template>

            <template #subnet-cell="{ row }">
              <ULink
                :to="`/subnets/${row.original.allocation.subnetId}`"
                class="font-mono text-sm hover:underline"
                @click.stop>
                {{ row.original.subnet?.cidrNotation ?? '-' }}
              </ULink>
            </template>

            <template #status-cell="{ row }">
              <UBadge
                :color="statusColor(row.original.allocation.status)"
                variant="subtle"
                size="sm">
                {{ row.original.allocation.status }}
              </UBadge>
            </template>

            <template #macAddress-cell="{ row }">
              <span class="font-mono text-sm">
                {{ row.original.allocation.macAddress || '-' }}
              </span>
            </template>

            <template #note-cell="{ row }">
              <span class="text-sm">
                {{ row.original.allocation.note || '-' }}
              </span>
            </template>

            <template #actions-cell="{ row }">
              <div class="flex justify-end gap-1" @click.stop>
                <IpsUpdateModal
                  :allocation="row.original.allocation"
                  :subnet-label="row.original.subnet?.cidrNotation"
                  @updated="loadAllocations">
                  <template #default="{ open }">
                    <UButton
                      icon="i-lucide-pencil"
                      color="neutral"
                      variant="ghost"
                      size="sm"
                      @click="open" />
                  </template>
                </IpsUpdateModal>

                <IpsDeleteModal
                  :id="row.original.allocation.id"
                  :ip-address="row.original.allocation.ipAddress"
                  :hostname="row.original.allocation.hostname"
                  @released="loadAllocations">
                  <template #default="{ open }">
                    <UButton
                      icon="i-heroicons-trash"
                      color="error"
                      variant="ghost"
                      size="sm"
                      @click="open" />
                  </template>
                </IpsDeleteModal>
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
              of {{ total }} {{ total === 1 ? 'allocation' : 'allocations' }}
            </div>

            <UPagination
              :page="pagination.page"
              :items-per-page="pagination.limit"
              :total="total"
              @update:page="(newPage: number) => (pagination.page = newPage)" />
          </div>
        </UCard>

        <p
          v-if="hasActiveFilters && !loading"
          class="mt-2 text-sm text-muted">
          Showing {{ visibleAllocations.length }} of {{ allocations.length }} allocations on this page.
          <UButton
            variant="link"
            color="neutral"
            size="sm"
            label="Clear filters"
            @click="clearFilters" />
        </p>
      </div>

      <!-- Empty state -->
      <div v-else-if="!errorMessage" class="py-16 text-center">
        <UIcon
          name="i-heroicons-arrows-right-left"
          class="mx-auto mb-4 size-16 text-muted" />

        <p class="text-xl font-semibold">
          {{ subnetFilter != null ? 'No allocations in this subnet' : 'No IP allocations found' }}
        </p>

        <p class="mt-2 mb-4 text-sm text-muted">
          Allocate an address to start tracking it.
        </p>

        <IpsAddModal
          :subnet-id="subnetFilter"
          @created="loadAllocations">
          <template #default="{ open }">
            <UButton
              color="primary"
              icon="i-heroicons-plus"
              label="Allocate IP"
              @click="open" />
          </template>
        </IpsAddModal>
      </div>
    </template>
  </UDashboardPanel>
</template>
