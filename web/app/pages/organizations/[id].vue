<script setup lang="ts">
import type { Organization } from '~/types'

const route = useRoute()

const organization = ref<Organization>()
const loading = ref(false)

onMounted(() => {
  loadOrganizationData()
})

function formatDate(dateString: string) {
  if (!dateString) {
    return 'N/A'
  }

  return new Date(dateString).toLocaleString()
}

async function loadOrganizationData() {
  loading.value = true

  try {
    const id = route.params.id

    const response = await $fetch<Organization>(`/app/v1/organizations/${id}`)

    organization.value = response
  } catch (error) {
    console.error('Failed to load organization:', error)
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
      <div v-if="loading" class="flex items-center justify-center h-64">
        <UIcon name="i-heroicons-arrow-path" class="w-8 h-8 animate-spin" />
      </div>

      <div v-else-if="organization">
        <!-- Options Edit / Delete -->
        <div class="flex w-full justify-between gap-2 mb-4">
          <UButton
to="/organizations"
icon="i-heroicons-arrow-left"
variant="outline"
class="rounded-none"
            color="neutral" />

          <div>
            <OrganizationsUpdateModal :organization="organization" class="mr-2" @updated="loadOrganizationData" />

            <OrganizationsDeleteModal :name="organization.name" />
          </div>
        </div>

        <!-- Card Organization Information -->
        <div>
          <UCard class="rounded-none">
            <template #header>
              <div class="flex items-center justify-between">
                <h3 class="text-lg font-semibold">Organization Information</h3>
                <p>
                  {{ organization.active ? 'Active' : 'Inactive' }}
                </p>
              </div>
            </template>

            <div class="grid md:grid-cols-2 gap-6">
              <div>
                <label class="text-sm font-medium text-gray-500 dark:text-gray-400">Name</label>
                <p class="mt-1 text-base">{{ organization.name }}</p>
              </div>

              <div>
                <label class="text-sm font-medium text-gray-500 dark:text-gray-400">Code</label>
                <p class="mt-1 text-base">{{ organization.code }}</p>
              </div>

              <div class="md:col-span-2">
                <label class="text-sm font-medium text-gray-500 dark:text-gray-400">Description</label>
                <p class="mt-1 text-base">{{ organization.description || 'No description.' }}</p>
              </div>

              <div class="md:col-span-2">
                <label class="text-sm font-medium text-gray-500 dark:text-gray-400">Contact</label>
                <p class="mt-1 text-base">{{ organization.contact || 'N/A' }}</p>
              </div>

              <div>
                <label class="text-sm font-medium text-gray-500 dark:text-gray-400">Created At</label>
                <p class="mt-1 text-base">{{ formatDate(organization.createdAt) }}</p>
              </div>

              <div>
                <label class="text-sm font-medium text-gray-500 dark:text-gray-400">Updated At</label>
                <p class="mt-1 text-base">{{ formatDate(organization.updatedAt) }}</p>
              </div>
            </div>
          </UCard>
        </div>
      </div>

    </template>
  </UDashboardPanel>
</template>
