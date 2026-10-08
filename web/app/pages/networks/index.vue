<script setup lang="ts">
import { h, resolveComponent } from 'vue'
import { getPaginationRowModel } from '@tanstack/vue-table'
import type { TableColumn } from '@nuxt/ui'
import type { Organization, Network } from '~/types'


type NetworkOrg = Network & {
  organization?: Organization
}

const table = useTemplateRef('table')

// Data
const networks = ref<NetworkOrg[]>([])
const organizations = ref<Organization[]>([])

// Filters
const searchText = ref('')
const tagFilter = ref('')

// Loading
const loading = ref(false)

// Pagination
const pagination = ref({
  pageIndex: 0,
  pageSize: 15
})

// Filter networks by tag
const filteredNetworks = computed(() => {
  const tag = tagFilter.value.trim().toLowerCase()

  if (!tag) {
    return networks.value
  }

  return networks.value.filter(network =>
    network.tags?.some(networkTag =>
      networkTag.toLowerCase().includes(tag)
    )
  )
})

// Reset pagination when tag filter changes
watch(tagFilter, () => {
  pagination.value.pageIndex = 0
})

// Reset pagination when global search changes
watch(searchText, () => {
  pagination.value.pageIndex = 0
})

// Columns
const columns: TableColumn<Network>[] = [
  {
    accessorKey: 'id',
    header: '#',
    cell: ({ row }) => `#${row.original.id}`
  },

  {
    accessorKey: 'network',
    header: 'Network',
    cell: ({ row }) => {
      const network = row.original

      return `${network.network}/${network.cidr}`
    }
  },

  {
    id: 'organizationCode',
    header: 'Code',
    accessorFn: row => row.organization?.code ?? '-'
  },

  {
    id: 'organizationName',
    header: 'Organization',
    accessorFn: row => row.organization?.name ?? '-'
  },

  {
    accessorKey: 'description',
    header: 'Description',
    cell: ({ row }) => row.original.description || '-'
  },

  {
    accessorKey: 'tags',
    header: 'Tags',
    cell: ({ row }) => {
      const tags = row.original.tags || []

      // Return strings e.g., tag1, tag2
      // return tags.length > 0
      //   ? tags.join(', ')
      //   : '-'

      // Return badges
      return h(
        'div',
        {
          class: 'flex flex-wrap gap-1'
        },
        tags.map(tag =>
          h(
            resolveComponent('UBadge'),
            {
              key: tag,
              icon: 'i-heroicons-tag',
              color: 'neutral',
              size: 'sm',
              variant: 'subtle'
            },
            () => tag
          )
        )
      )
    }
  },

  {
    id: 'utilization',
    header: 'Utilization',
    cell: () => '15.0%'
  },

  {
    id: 'stats',
    header: 'Statistics',
    cell: () => '8/254 IPs'
  }
]

// Row click
function handleRowClick(
  _event: Event,
  row: { original: Network }
) {
  navigateTo(`/networks/${row.original.id}`)
}

onMounted(() => {
  loadData()
})

// Load data
async function loadData() {
  loading.value = true

  try {
    const [
      networksResponse,
      organizationsResponse
    ] = await Promise.all([
      $fetch<{ networks: Network[] }>('/app/v1/networks'),
      $fetch<{ organizations: Organization[] }>('/app/v1/organizations')
    ])

    organizations.value = organizationsResponse.organizations || []

    const organizationMap = new Map(
      organizations.value.map(organization => [
        organization.id,
        organization
      ])
    )

    networks.value = (networksResponse.networks || []).map(network => ({
      ...network,
      organization: organizationMap.get(network.organizationId)
    }))
  } catch (error) {
    console.error('Failed to load data:', error)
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
      <!-- Filters -->
      <div class="flex flex-wrap items-center justify-between gap-2 mb-4">
        <!-- Search -->
        <UInput
v-model="searchText"
class="flex-1 min-w-[320px]"
icon="i-heroicons-magnifying-glass"
          placeholder="Search network block..." />

        <!-- Tag filter -->
        <UInput
v-model="tagFilter"
class="w-full sm:w-[310px]"
icon="i-heroicons-tag"
placeholder="Filter by tag..." />

        <!-- Create -->
        <NetworksAddModal class="ml-auto" @created="loadData" />
      </div>

      <!-- Loading -->
      <div v-if="loading" class="flex justify-center py-8">
        <UIcon name="i-lucide-loader-circle" class="size-6 animate-spin" />
      </div>

      <!-- Networks -->
      <div v-else-if="networks.length > 0">
        <!-- Table container -->
        <UCard
:ui="{
          body: 'p-0 sm:p-0'
        }"
class="overflow-hidden border-default">
          <!-- Table -->
          <UTable
ref="table"
v-model:pagination="pagination"
v-model:global-filter="searchText"
            :data="filteredNetworks"
:columns="columns"
:pagination-options="{
              getPaginationRowModel: getPaginationRowModel()
            }"
class="cursor-pointer"
@select="handleRowClick" />

          <!-- Pagination -->
          <div
v-if="table?.tableApi"
            class="flex flex-wrap items-center justify-between gap-3 border-t border-default px-4 py-3">
            <div class="text-sm text-muted">
              {{ table.tableApi.getFilteredRowModel().rows.length }}
              networks
            </div>

            <UPagination
:page="pagination.pageIndex + 1"
:items-per-page="pagination.pageSize"
              :total="table.tableApi.getFilteredRowModel().rows.length"
@update:page="page => {
                pagination.pageIndex = page - 1
              }" />
          </div>
        </UCard>
      </div>

      <!-- Empty state -->
      <div v-else class="py-8 text-center text-gray-500">
        No networks found.
      </div>
    </template>
  </UDashboardPanel>
</template>
