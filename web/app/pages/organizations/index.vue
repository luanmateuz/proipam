<script setup lang="ts">
import type { Organization, OrganizationsResponse } from '~/types'

const organizations = ref<Organization[]>([])
const loading = ref(false)

const searchOrganization = ref('')

onMounted(() => {
  loadOrganizations()
})

function handleClick(id: number) {
  navigateTo(`/organizations/${id}`)
}

async function loadOrganizations() {
  loading.value = true

  try {
    const response = await $fetch<OrganizationsResponse>('/app/v1/organizations')

    organizations.value = response.organizations || []
  } catch (error) {
    console.log('Failed to load organizations:', error)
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
      </UDashboardNavbar>
    </template>

    <template #body>
      <div class="flex flex-wrap items-center justify-between gap-1.5 mb-4">
        <UInput
v-model="searchOrganization"
class="max-w-sm"
icon="i-lucide-search"
          placeholder="Search organization..." />

        <OrganizationsAddModal @created="loadOrganizations" />
      </div>

      <!-- Loading -->
      <div v-if="loading" class="flex justify-center py-8">
        <UIcon name="i-lucide-loader-circle" class="size-6 animate-spin" />
      </div>

      <!-- Organizations -->
      <div v-else class="flex flex-wrap items-center justify-between gap-4">
        <UCard
v-for="organization in organizations"
:key="organization.id"
          class="cursor-pointer w-full rounded-none hover:ring-primary transition"
          @click="handleClick(organization.id)">
          <div class="flex items-start justify-between">
            <div>
              <p class="font-medium">
                {{ organization.name }}
              </p>

              <p class="text-sm text-gray-500">
                {{ organization.code }}
              </p>
            </div>

            <UIcon name="i-heroicons-building-office" class="size-5 text-gray-400" />
          </div>

          <template #footer>
            <p class="text-sm text-gray-400">
              {{ organization.description }}
            </p>
          </template>
        </UCard>
      </div>

      <!-- Empty state -->
      <div v-if="!loading && organizations.length === 0" class="py-8 text-center text-gray-500">
        No organizations found.
      </div>
    </template>
  </UDashboardPanel>
</template>
