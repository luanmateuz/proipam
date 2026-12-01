<script setup lang="ts">
import type { Organization } from '~/types'

const api = useApi()

const route = useRoute()
const { getApiError } = useApiError()

const organization = ref<Organization>()
const loading = ref(false)
const errorMessage = ref<string | null>(null)
const notFound = ref(false)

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
  errorMessage.value = null
  notFound.value = false

  try {
    const id = route.params.id

    const response = await api<Organization>(`/api/v1/organizations/${id}`)

    organization.value = response
  } catch (error) {
    organization.value = undefined

    const apiError = getApiError(error)

    if (apiError?.code === 'NOT_FOUND') {
      notFound.value = true
    } else {
      errorMessage.value
        = apiError?.message ?? 'Failed to load the organization'
    }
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
      <!-- Error -->
      <UAlert
        v-if="errorMessage"
        color="error"
        variant="soft"
        class="mb-4">
        <template #title>
          <span class="font-semibold">Error loading organization</span>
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
              @click="loadOrganizationData" />
          </div>
        </template>
      </UAlert>

      <div v-if="loading" class="flex h-64 items-center justify-center">
        <UIcon name="i-lucide-loader-circle" class="size-8 animate-spin" />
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

      <!-- Not found -->
      <div v-else-if="notFound" class="py-12 text-center">
        <UIcon
          name="i-heroicons-exclamation-triangle"
          class="mx-auto mb-4 size-16 text-muted" />

        <p class="text-xl font-semibold">
          Organization not found
        </p>

        <p class="mt-2 text-sm text-muted">
          This organization does not exist or has been deleted.
        </p>

        <UButton
          to="/organizations"
          class="mt-4"
          variant="outline"
          color="neutral"
          label="Back to Organizations" />
      </div>
    </template>
  </UDashboardPanel>
</template>
