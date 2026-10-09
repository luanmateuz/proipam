<script setup lang="ts">
import { h, resolveComponent } from 'vue'
import type { TableColumn } from '@nuxt/ui'
import type { Subnet, SubnetsResponse } from '~/types'

const table = useTemplateRef('table')

// Data
const subnets = ref<Subnet[]>([])

// Loading
const loading = ref(false)

// Pagination
const pagination = ref({
  pageIndex: 0,
  pageSize: 15
})

// Columns
const columns: TableColumn<Subnet>[] = [
  // {
  //   accessorKey: 'id',
  //   header: '#',
  //   cell: ({ row }) => `#${row.original.id}`
  // },

  {
    accessorKey: 'network',
    header: 'Subnet',
    cell: ({ row }) => {
      return h(
        'div',
        {
        },
        [
          h(
            'p',
            {
              class: 'font-medium'
            },
            row.original.cidrNotation
          ),
          h(
            'p',
            {
              class: 'font-sm text-gray-400'
            },
            row.original.name
          ),
        ]
      )
    }
  },
  // {
  //   accessorKey: 'name',
  //   header: 'Name',
  //   cell: ({ row }) => `${row.original.name}`
  // },
  // {
  //   accessorKey: 'cidrNotation',
  //   header: 'Network',
  //   cell: ({ row }) => `${row.original.cidrNotation}`
  // },

  {
    accessorKey: 'description',
    header: 'Description',
    cell: ({ row }) => row.original.description || '-'
  },

  // {
  //   accessorKey: 'vlanId',
  //   header: 'VLAN ID',
  //   cell: ({ row }) => `${row.original.vlanId}` || '-'
  // },
  {
    accessorKey: 'vlanId',
    header: 'VLAN',
    cell: ({ row }) => {

      if (row.original.vlanId== null) {
        return '-'
      }

      const vlan = `VLAN ${row.original.vlanId}`;

      return h(
        resolveComponent('UBadge'),
        {
          key: vlan,
          // icon: 'i-heroicons-tag',
          color: 'secondary',
          variant: 'subtle',
          size: 'sm'
        },
        () => vlan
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
  row: { original: Subnet }
) {
  navigateTo(`/subnets/${row.original.id}`)
}

onMounted(() => {
  loadData()
})

// Load data
async function loadData() {
  loading.value = true

  try {
    const subnetResponse = await $fetch<SubnetsResponse>('/app/v1/subnets')

    subnets.value = subnetResponse.subnets || []
    console.log(subnets.value)
  } catch (error) {
    console.error('Failed to load data:', error)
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
      </UDashboardNavbar>
    </template>

    <!-- Body -->
    <template #body>
      <!-- Filters -->
      <div class="flex flex-wrap items-center justify-end gap-2 mb-4">
        <!-- Create -->
        <!-- <SubnetsAddModal class="ml-auto" @created="loadData" /> -->
      </div>

      <!-- Loading -->
      <div v-if="loading" class="flex justify-center py-8">
        <UIcon name="i-lucide-loader-circle" class="size-6 animate-spin" />
      </div>

      <!-- Subnets -->
      <div v-else-if="subnets.length > 0">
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
:columns="columns"
:data="subnets"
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
        No subnets found.
      </div>
    </template>
  </UDashboardPanel>
</template>
