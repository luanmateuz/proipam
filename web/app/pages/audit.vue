<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import type {
  AuditAction,
  AuditEvent,
  AuditEventDetail,
  AuditEventsResponse,
  AuditResourceType
} from '~/types'

const api = useApi()
const { getApiError, handleApiError } = useApiError()

// Data
const events = ref<AuditEvent[]>([])
const total = ref(0)

// Loading
const loading = ref(false)
const errorMessage = ref<string | null>(null)

// Filters, sent to the API
const resourceTypeFilter = ref<AuditResourceType | 'all'>('all')
const actionFilter = ref<AuditAction | 'all'>('all')
const resourceIdFilter = ref('')

// Pagination
const pagination = ref({
  page: 1,
  // limit: 20
  limit: 10
})

const resourceTypeItems = [
  { value: 'all', label: 'All resources' },
  { value: 'organization', label: 'Organization' },
  { value: 'network', label: 'Network' },
  { value: 'subnet', label: 'Subnet' },
  { value: 'ip', label: 'IP' },
  { value: 'admin', label: 'Administrator' }
]

const actionItems = [
  { value: 'all', label: 'All actions' },
  { value: 'create', label: 'Create' },
  { value: 'update', label: 'Update' },
  { value: 'delete', label: 'Delete' },
  { value: 'discovery_start', label: 'Discovery start' },
  { value: 'discovery_finish', label: 'Discovery finish' }
]

const hasActiveFilters = computed(() =>
  resourceTypeFilter.value !== 'all'
  || actionFilter.value !== 'all'
  || resourceIdFilter.value.trim() !== ''
)

// Only a positive integer filters by resource, anything else is ignored.
const resourceId = computed(() => {
  const value = Number(resourceIdFilter.value.trim())
  return Number.isInteger(value) && value > 0 ? value : null
})

const columns: TableColumn<AuditEvent>[] = [
  { id: 'occurredAt', header: 'Time' },
  { id: 'actor', header: 'Author' },
  { id: 'action', header: 'Action' },
  { id: 'resource', header: 'Resource' }
]

function formatDate(dateString: string) {
  return new Date(dateString).toLocaleString()
}

function actionLabel(action: AuditAction) {
  return actionItems.find(item => item.value === action)?.label ?? action
}

function actionColor(action: AuditAction) {
  switch (action) {
    case 'create':
      return 'success'
    case 'update':
      return 'info'
    case 'delete':
      return 'error'
    default:
      return 'neutral'
  }
}

function resourceLabel(resourceType: AuditResourceType) {
  return resourceTypeItems.find(item => item.value === resourceType)?.label ?? resourceType
}

function credentialLabel(event: AuditEvent) {
  switch (event.credential) {
    case 'session':
      return 'Session'
    case 'api':
      return 'API token'
    default:
      return event.actor === 'cli' ? 'Command line' : 'No authentication'
  }
}

function clearFilters() {
  resourceTypeFilter.value = 'all'
  actionFilter.value = 'all'
  resourceIdFilter.value = ''
}

watch(() => pagination.value.page, () => {
  loadEvents()
})

watch([resourceTypeFilter, actionFilter, resourceId], () => {
  if (pagination.value.page === 1) {
    loadEvents()
  } else {
    // The page watcher reloads.
    pagination.value.page = 1
  }
})

onMounted(() => {
  loadEvents()
})

async function loadEvents() {
  loading.value = true
  errorMessage.value = null

  try {
    const { page, limit } = pagination.value

    const query = new URLSearchParams({
      page: String(page),
      limit: String(limit)
    })

    if (resourceTypeFilter.value !== 'all') {
      query.set('resourceType', resourceTypeFilter.value)
    }

    if (actionFilter.value !== 'all') {
      query.set('action', actionFilter.value)
    }

    if (resourceId.value != null) {
      query.set('resourceId', String(resourceId.value))
    }

    const response = await api<AuditEventsResponse>(`/api/v1/audit?${query.toString()}`)

    events.value = response.events || []
    total.value = response.total || 0
  } catch (error) {
    events.value = []
    total.value = 0
    errorMessage.value = getApiError(error)?.message ?? 'Failed to load the audit log'
  } finally {
    loading.value = false
  }
}

// Event detail
const detailOpen = ref(false)
const detailLoading = ref(false)
const detail = ref<AuditEventDetail | null>(null)

// The fields whose value differs between before and after, for updates.
const changedFields = computed(() => {
  const before = detail.value?.before
  const after = detail.value?.after

  if (!before || !after) {
    return []
  }

  const keys = new Set([...Object.keys(before), ...Object.keys(after)])

  return [...keys].filter(key => JSON.stringify(before[key]) !== JSON.stringify(after[key]))
})

function formatSnapshot(snapshot: Record<string, unknown> | null) {
  return JSON.stringify(snapshot, null, 2)
}

async function openDetail(_event: Event, row: { original: AuditEvent }) {
  detail.value = null
  detailOpen.value = true
  detailLoading.value = true

  try {
    detail.value = await api<AuditEventDetail>(`/api/v1/audit/${row.original.id}`)
  } catch (error) {
    detailOpen.value = false
    handleApiError(error)
  } finally {
    detailLoading.value = false
  }
}
</script>

<template>
  <UDashboardPanel id="audit">
    <!-- Header -->
    <template #header>
      <UDashboardNavbar title="Audit Log">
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
            @click="loadEvents" />
        </template>
      </UDashboardNavbar>
    </template>

    <!-- Body -->
    <template #body>
      <!-- Filters -->
      <div class="mb-4 flex flex-wrap items-center gap-2">
        <USelectMenu
          v-model="resourceTypeFilter"
          :items="resourceTypeItems"
          label-key="label"
          value-key="value"
          class="w-full sm:w-[200px]" />

        <UInput
          v-model="resourceIdFilter"
          inputmode="numeric"
          placeholder="Resource ID"
          class="w-full sm:w-[140px]" />

        <USelectMenu
          v-model="actionFilter"
          :items="actionItems"
          label-key="label"
          value-key="value"
          class="w-full sm:w-[200px]" />

        <UButton
          v-if="hasActiveFilters"
          variant="link"
          color="neutral"
          size="sm"
          label="Clear filters"
          @click="clearFilters" />
      </div>

      <!-- Error -->
      <UAlert
        v-if="errorMessage"
        color="error"
        variant="soft"
        class="mb-4">
        <template #title>
          <span class="font-semibold">Error loading the audit log</span>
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
              @click="loadEvents" />
          </div>
        </template>
      </UAlert>

      <!-- Events -->
      <div v-if="loading || events.length > 0">
        <UCard
          :ui="{ body: 'p-0 sm:p-0' }"
          class="overflow-hidden border-default">
          <UTable
            :data="events"
            :columns="columns"
            :loading="loading"
            empty="No events match your filters."
            class="w-full"
            @select="openDetail">
            <template #occurredAt-cell="{ row }">
              <span class="text-sm whitespace-nowrap">
                {{ formatDate(row.original.occurredAt) }}
              </span>
            </template>

            <template #actor-cell="{ row }">
              <div>
                <p class="font-medium">
                  {{ row.original.actor }}
                </p>
                <p class="text-sm text-muted">
                  {{ credentialLabel(row.original) }}
                </p>
              </div>
            </template>

            <template #action-cell="{ row }">
              <UBadge
                :color="actionColor(row.original.action)"
                variant="subtle"
                size="sm">
                {{ actionLabel(row.original.action) }}
              </UBadge>
            </template>

            <template #resource-cell="{ row }">
              <span class="text-sm">
                {{ resourceLabel(row.original.resourceType) }}
                <span class="font-mono text-muted">#{{ row.original.resourceId }}</span>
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
              of {{ total }} {{ total === 1 ? 'event' : 'events' }}
            </div>

            <UPagination
              :page="pagination.page"
              :items-per-page="pagination.limit"
              :total="total"
              @update:page="(newPage: number) => (pagination.page = newPage)" />
          </div>
        </UCard>
      </div>

      <!-- Empty state -->
      <div v-else-if="!errorMessage" class="py-16 text-center">
        <UIcon
          name="i-lucide-scroll-text"
          class="mx-auto mb-4 size-16 text-muted" />

        <p class="text-xl font-semibold">
          {{ hasActiveFilters ? 'No events match your filters' : 'No events recorded yet' }}
        </p>

        <p class="mt-2 text-sm text-muted">
          Every change to the IPAM, to the administrator and every discovery sweep is recorded here.
        </p>
      </div>

      <!-- Event detail -->
      <UModal
        v-model:open="detailOpen"
        :title="detail ? `${actionLabel(detail.action)} of ${resourceLabel(detail.resourceType)} #${detail.resourceId}` : 'Event'"
        :description="detail ? `${formatDate(detail.occurredAt)} by ${detail.actor} (${credentialLabel(detail)})` : 'Loading the event...'"
        :ui="{ content: 'sm:max-w-5xl' }">
        <template #body>
          <div v-if="detailLoading" class="flex justify-center py-8">
            <UIcon name="i-heroicons-arrow-path" class="size-6 animate-spin text-muted" />
          </div>

          <div v-else-if="detail" class="space-y-4">
            <div v-if="changedFields.length > 0" class="flex flex-wrap items-center gap-1 text-sm">
              <span class="text-muted">Changed:</span>
              <UBadge
                v-for="field in changedFields"
                :key="field"
                color="info"
                variant="subtle"
                size="sm">
                {{ field }}
              </UBadge>
            </div>

            <div class="grid gap-4 md:grid-cols-2">
              <div>
                <p class="mb-2 text-sm font-semibold">
                  Before
                </p>
                <pre
                  v-if="detail.before"
                  class="max-h-[60vh] overflow-auto rounded-md bg-elevated p-3 font-mono text-xs">{{ formatSnapshot(detail.before) }}</pre>
                <p v-else class="rounded-md bg-elevated p-3 text-sm text-muted">
                  Nothing before this event.
                </p>
              </div>

              <div>
                <p class="mb-2 text-sm font-semibold">
                  After
                </p>
                <pre
                  v-if="detail.after"
                  class="max-h-[60vh] overflow-auto rounded-md bg-elevated p-3 font-mono text-xs">{{ formatSnapshot(detail.after) }}</pre>
                <p v-else class="rounded-md bg-elevated p-3 text-sm text-muted">
                  Nothing after this event.
                </p>
              </div>
            </div>
          </div>
        </template>
      </UModal>
    </template>
  </UDashboardPanel>
</template>
