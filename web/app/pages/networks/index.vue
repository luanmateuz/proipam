<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import type {
  NetworkSummaryResponse,
  NetworksListResponse,
  Organization
} from '~/types'

const api = useApi()

type NetworkSummaryWithOrg = NetworkSummaryResponse & {
  organization?: Organization
}

const { getApiError } = useApiError()
const { formatUtilization } = useUtilization()

// Data
const networks = ref<NetworkSummaryWithOrg[]>([])
const organizations = ref<Organization[]>([])
const total = ref(0)

// Loading
const loading = ref(false)
const errorMessage = ref<string | null>(null)

// Filters. Both narrow the current page only, since pagination is server-side.
const searchText = ref('')
const tagFilter = ref('')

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

const hasActiveFilters = computed(
  () => searchText.value.trim() !== '' || tagFilter.value.trim() !== ''
)

const visibleNetworks = computed(() => {
  let filtered = networks.value

  const tag = tagFilter.value.trim().toLowerCase()

  if (tag) {
    filtered = filtered.filter(summary =>
      summary.network.tags?.some(networkTag =>
        networkTag.toLowerCase().includes(tag)
      )
    )
  }

  const search = searchText.value.trim().toLowerCase()

  if (search) {
    filtered = filtered.filter((summary) => {
      const network = summary.network
      const organization = summary.organization

      return (
        network.network.toLowerCase().includes(search)
        || network.description?.toLowerCase().includes(search)
        || organization?.name?.toLowerCase().includes(search)
        || organization?.code?.toLowerCase().includes(search)
      )
    })
  }

  return filtered
})

const columns: TableColumn<NetworkSummaryWithOrg>[] = [
  { id: 'id', header: '#' },
  { id: 'network', header: 'Network' },
  { id: 'organizationCode', header: 'Code' },
  { id: 'organizationName', header: 'Organization' },
  { id: 'description', header: 'Description' },
  { id: 'tags', header: 'Tags' },
  { id: 'utilization', header: 'Utilization' },
  { id: 'stats', header: 'Statistics' }
]

function clearFilters() {
  searchText.value = ''
  tagFilter.value = ''
}

function handleRowSelect(
  _event: Event,
  row: { original: NetworkSummaryWithOrg }
) {
  navigateTo(`/networks/${row.original.network.id}`)
}

onMounted(() => {
  loadData()
})

async function loadData() {
  loading.value = true
  errorMessage.value = null

  try {
    const { page, limit } = pagination.value

    const [networksResponse, organizationsResponse] = await Promise.all([
      api<NetworksListResponse>(
        `/api/v1/networks?page=${page}&limit=${limit}`
      ),
      api<{ organizations: Organization[] }>(
        '/api/v1/organizations?page=1&limit=100'
      )
    ])

    organizations.value = organizationsResponse.organizations || []

    const organizationMap = new Map(
      organizations.value.map(organization => [organization.id, organization])
    )

    networks.value = (networksResponse.networks || []).map(summary => ({
      ...summary,
      organization: organizationMap.get(summary.network.organizationId)
    }))

    total.value = networksResponse.total || 0
  } catch (error) {
    networks.value = []
    total.value = 0
    errorMessage.value = getApiError(error)?.message ?? 'Failed to load networks'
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
          class="min-w-[280px] flex-1"
          icon="i-heroicons-magnifying-glass"
          placeholder="Filter this page by network, description, org..." />

        <UInput
          v-model="tagFilter"
          class="w-full sm:w-[240px]"
          icon="i-heroicons-tag"
          placeholder="Filter by tag..." />

        <NetworksAddModal class="ml-auto" @created="loadData" />
      </div>

      <!-- Error -->
      <UAlert
        v-if="errorMessage"
        color="error"
        variant="soft"
        class="mb-4">
        <template #title>
          <span class="font-semibold">Error loading networks</span>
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

      <!-- Networks -->
      <div v-if="loading || networks.length > 0">
        <UCard
          :ui="{ body: 'p-0 sm:p-0' }"
          class="overflow-hidden border-default">
          <UTable
            :data="visibleNetworks"
            :columns="columns"
            :loading="loading"
            empty="No networks match your filters."
            class="w-full"
            @select="handleRowSelect">
            <template #id-cell="{ row }">
              #{{ row.original.network.id }}
            </template>

            <template #network-cell="{ row }">
              <span class="font-mono font-medium">
                {{ row.original.network.cidrNotation }}
              </span>
            </template>

            <template #organizationCode-cell="{ row }">
              {{ row.original.organization?.code ?? '-' }}
            </template>

            <template #organizationName-cell="{ row }">
              {{ row.original.organization?.name ?? '-' }}
            </template>

            <template #description-cell="{ row }">
              <span class="text-sm">
                {{ row.original.network.description || '-' }}
              </span>
            </template>

            <template #tags-cell="{ row }">
              <div class="flex flex-wrap gap-1">
                <UBadge
                  v-for="tag in row.original.network.tags"
                  :key="tag"
                  icon="i-heroicons-tag"
                  color="neutral"
                  size="sm"
                  variant="subtle">
                  {{ tag }}
                </UBadge>
                <span v-if="!row.original.network.tags?.length">-</span>
              </div>
            </template>

            <template #utilization-cell="{ row }">
              {{ formatUtilization(row.original.utilization) }}
            </template>

            <template #stats-cell="{ row }">
              <span class="text-sm">
                {{ row.original.allocatedIPs }}/{{ row.original.usableIPs }} IPs
              </span>
            </template>
          </UTable>

          <!-- Pagination -->
          <div
            v-if="total > pagination.limit"
            class="flex items-center justify-between border-t border-default px-4 py-3">
            <div class="text-sm text-muted">
              Showing {{ Math.min(((pagination.page - 1) * pagination.limit) + 1, total) }}
              to {{ Math.min(pagination.page * pagination.limit, total) }}
              of {{ total }} {{ total === 1 ? 'network' : 'networks' }}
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
          Showing {{ visibleNetworks.length }} of {{ networks.length }} networks on this page.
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
          name="i-heroicons-cloud"
          class="mx-auto mb-4 size-16 text-muted" />

        <p class="text-xl font-semibold">
          No networks found
        </p>

        <p class="mt-2 mb-4 text-sm text-muted">
          Get started by creating your first network block.
        </p>

        <NetworksAddModal @created="loadData" />
      </div>
    </template>
  </UDashboardPanel>
</template>
