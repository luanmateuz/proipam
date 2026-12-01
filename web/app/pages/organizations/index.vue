<script setup lang="ts">
import type { Organization, OrganizationsResponse } from '~/types'

const api = useApi()

const { getApiError } = useApiError()

const organizations = ref<Organization[]>([])
const total = ref(0)

const loading = ref(false)
const errorMessage = ref<string | null>(null)

const searchOrganization = ref('')
const activeOnly = ref(false)

const pagination = ref({
  page: 1,
  limit: 12
})

watch(() => pagination.value.page, () => {
  loadOrganizations()
})

watch(activeOnly, () => {
  pagination.value.page = 1
  loadOrganizations()
})

const visibleOrganizations = computed(() => {
  const search = searchOrganization.value.trim().toLowerCase()

  if (!search) {
    return organizations.value
  }

  return organizations.value.filter(organization =>
    organization.name?.toLowerCase().includes(search)
    || organization.code?.toLowerCase().includes(search)
    || organization.description?.toLowerCase().includes(search)
    || organization.contact?.toLowerCase().includes(search)
  )
})

function handleClick(id: number) {
  navigateTo(`/organizations/${id}`)
}

onMounted(() => {
  loadOrganizations()
})

async function loadOrganizations() {
  loading.value = true
  errorMessage.value = null

  try {
    const { page, limit } = pagination.value

    const query = new URLSearchParams({
      page: String(page),
      limit: String(limit)
    })

    if (activeOnly.value) {
      query.set('active', 'true')
    }

    const response = await api<OrganizationsResponse>(
      `/api/v1/organizations?${query.toString()}`
    )

    organizations.value = response.organizations || []
    total.value = response.total || 0
  } catch (error) {
    organizations.value = []
    total.value = 0
    errorMessage.value
      = getApiError(error)?.message ?? 'Failed to load organizations'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <UDashboardPanel id="organizations">
    <template #header>
      <UDashboardNavbar title="Organizations">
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
            @click="loadOrganizations" />
        </template>
      </UDashboardNavbar>
    </template>

    <template #body>
      <!-- Filters -->
      <div class="mb-4 flex flex-wrap items-center gap-2">
        <UInput
          v-model="searchOrganization"
          class="min-w-[260px] flex-1"
          icon="i-lucide-search"
          placeholder="Filter this page by name, code, contact..." />

        <USwitch v-model="activeOnly" label="Active only" />

        <OrganizationsAddModal class="ml-auto" @created="loadOrganizations" />
      </div>

      <!-- Error -->
      <UAlert
        v-if="errorMessage"
        color="error"
        variant="soft"
        class="mb-4">
        <template #title>
          <span class="font-semibold">Error loading organizations</span>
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
              @click="loadOrganizations" />
          </div>
        </template>
      </UAlert>

      <!-- Loading -->
      <div v-if="loading" class="flex justify-center py-8">
        <UIcon name="i-lucide-loader-circle" class="size-6 animate-spin" />
      </div>

      <!-- Organizations -->
      <div v-else-if="organizations.length > 0">
        <div class="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
          <UCard
            v-for="organization in visibleOrganizations"
            :key="organization.id"
            class="cursor-pointer transition hover:ring-primary"
            @click="handleClick(organization.id)">
            <div class="flex items-start justify-between gap-2">
              <div class="min-w-0">
                <p class="truncate font-medium">
                  {{ organization.name }}
                </p>

                <p class="text-sm text-muted">
                  {{ organization.code }}
                </p>
              </div>

              <UBadge
                :color="organization.active ? 'success' : 'neutral'"
                variant="subtle"
                size="sm">
                {{ organization.active ? 'Active' : 'Inactive' }}
              </UBadge>
            </div>

            <template #footer>
              <p class="line-clamp-2 text-sm text-muted">
                {{ organization.description || 'No description' }}
              </p>
            </template>
          </UCard>
        </div>

        <!-- No search results -->
        <div
          v-if="visibleOrganizations.length === 0"
          class="py-12 text-center">
          <UIcon
            name="i-heroicons-funnel"
            class="mx-auto mb-3 size-12 text-muted" />

          <p class="font-medium">
            No organizations match your search
          </p>

          <UButton
            variant="outline"
            color="neutral"
            size="sm"
            class="mt-3"
            label="Clear search"
            @click="searchOrganization = ''" />
        </div>

        <!-- Pagination -->
        <div
          v-if="total > pagination.limit"
          class="mt-4 flex items-center justify-between border-t border-default pt-4">
          <div class="text-sm text-muted">
            Showing {{ Math.min(((pagination.page - 1) * pagination.limit) + 1, total) }}
            to {{ Math.min(pagination.page * pagination.limit, total) }}
            of {{ total }} {{ total === 1 ? 'organization' : 'organizations' }}
          </div>

          <UPagination
            :page="pagination.page"
            :items-per-page="pagination.limit"
            :total="total"
            @update:page="(newPage: number) => (pagination.page = newPage)" />
        </div>
      </div>

      <!-- Empty state -->
      <div v-else-if="!errorMessage" class="py-16 text-center">
        <UIcon
          name="i-heroicons-building-office"
          class="mx-auto mb-4 size-16 text-muted" />

        <p class="text-xl font-semibold">
          No organizations found
        </p>

        <p class="mt-2 mb-4 text-sm text-muted">
          Get started by creating your first organization.
        </p>

        <OrganizationsAddModal @created="loadOrganizations" />
      </div>
    </template>
  </UDashboardPanel>
</template>
