<script setup lang="ts">
import type {
  AllocationStatus,
  IPAllocation,
  IPAllocationDetailResponse,
  NetworkResponse,
  SubnetDetailResponse,
  SubnetResponse,
  SubnetStatistics
} from '~/types'

const route = useRoute()
const { getApiError } = useApiError()

const allocation = ref<IPAllocation | null>(null)
const subnet = ref<SubnetResponse | null>(null)
const network = ref<NetworkResponse | null>(null)
const statistics = ref<SubnetStatistics | null>(null)

const loading = ref(false)
const errorMessage = ref<string | null>(null)
const notFound = ref(false)

function statusColor(status: AllocationStatus) {
  return status === 'assigned' ? 'success' : 'warning'
}

function formatDate(dateString: string) {
  if (!dateString) {
    return 'N/A'
  }

  return new Date(dateString).toLocaleString()
}

onMounted(() => {
  loadAllocation()
})

async function loadAllocation() {
  loading.value = true
  errorMessage.value = null
  notFound.value = false

  try {
    const response = await $fetch<IPAllocationDetailResponse>(
      `/app/v1/ips/${route.params.id}`
    )

    allocation.value = response.allocation
    subnet.value = response.subnet ?? null
    network.value = response.network ?? null

    if (response.subnet?.id) {
      await loadSubnetStatistics(response.subnet.id)
    }
  } catch (error) {
    allocation.value = null
    subnet.value = null
    network.value = null
    statistics.value = null

    const apiError = getApiError(error)

    if (apiError?.code === 'NOT_FOUND') {
      notFound.value = true
    } else {
      errorMessage.value = apiError?.message ?? 'Failed to load the allocation'
    }
  } finally {
    loading.value = false
  }
}

/**
 * The allocation payload carries the subnet's network and CIDR but not its
 * computed boundaries, so the network/broadcast addresses come from the subnet
 * endpoint rather than being recalculated here.
 *
 * Only the address and size fields are read: allocatedIPs, assignedIPs and
 * reservedIPs are still hardcoded to 1 by GetSubnetStatistics on the backend.
 */
async function loadSubnetStatistics(subnetId: number) {
  try {
    const response = await $fetch<SubnetDetailResponse>(
      `/app/v1/subnets/${subnetId}`
    )

    statistics.value = response.statistics ?? null
  } catch {
    // Supplementary data: the allocation itself still renders without it.
    statistics.value = null
  }
}
</script>

<template>
  <UDashboardPanel id="ip-details">
    <!-- Header -->
    <template #header>
      <UDashboardNavbar title="IP Allocation Details">
        <template #leading>
          <UDashboardSidebarCollapse />
        </template>
      </UDashboardNavbar>
    </template>

    <!-- Body -->
    <template #body>
      <!-- Error -->
      <UAlert
        v-if="errorMessage"
        color="error"
        variant="soft"
        class="mb-4">
        <template #title>
          <span class="font-semibold">Error loading allocation</span>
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
              @click="loadAllocation" />
          </div>
        </template>
      </UAlert>

      <!-- Loading -->
      <div v-if="loading" class="flex h-64 items-center justify-center">
        <UIcon name="i-lucide-loader-circle" class="size-8 animate-spin" />
      </div>

      <!-- Allocation -->
      <div v-else-if="allocation" class="space-y-6">
        <!-- Options -->
        <div class="flex w-full justify-between gap-2 mb-4">
          <!-- Back -->
          <UButton
            to="/ips"
            icon="i-heroicons-arrow-left"
            variant="outline"
            color="neutral"
            class="rounded-none" />

          <!-- Actions -->
          <div>
            <IpsUpdateModal
              :allocation="allocation"
              :subnet-label="subnet?.cidrNotation"
              @updated="loadAllocation">
              <template #default="{ open }">
                <UButton
                  label="Edit"
                  icon="i-heroicons-pencil"
                  color="info"
                  variant="outline"
                  @click="open" />
              </template>
            </IpsUpdateModal>

            <IpsDeleteModal
              :id="allocation.id"
              :ip-address="allocation.ipAddress"
              :hostname="allocation.hostname"
              redirect-to="/ips">
              <template #default="{ open }">
                <UButton
                  label="Release"
                  icon="i-heroicons-trash"
                  color="error"
                  variant="outline"
                  @click="open" />
              </template>
            </IpsDeleteModal>
          </div>
        </div>
        <!-- Allocation information -->
        <UCard>
          <template #header>
            <div class="flex items-center justify-between">
              <h3 class="text-lg font-semibold">
                IP Allocation Information
              </h3>

              <UBadge
                :color="statusColor(allocation.status)"
                variant="subtle"
                size="lg">
                {{ allocation.status }}
              </UBadge>
            </div>
          </template>

          <div class="grid grid-cols-1 gap-6 md:grid-cols-2">
            <div>
              <p class="text-sm font-medium text-muted">
                IP Address
              </p>
              <p class="mt-1 font-mono text-2xl font-bold">
                {{ allocation.ipAddress }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Hostname
              </p>
              <p class="mt-1 text-base">
                {{ allocation.hostname || 'Not set' }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Subnet
              </p>
              <UButton
                :to="`/subnets/${allocation.subnetId}`"
                :label="subnet?.cidrNotation || 'View Subnet'"
                variant="link"
                size="sm"
                class="h-auto p-0" />
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                MAC Address
              </p>
              <p class="mt-1 font-mono text-base">
                {{ allocation.macAddress || 'Not set' }}
              </p>
            </div>

            <div class="md:col-span-2">
              <p class="text-sm font-medium text-muted">
                Note
              </p>
              <p class="mt-1 text-base">
                {{ allocation.note || 'No note' }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Created At
              </p>
              <p class="mt-1 text-base">
                {{ formatDate(allocation.createdAt) }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Updated At
              </p>
              <p class="mt-1 text-base">
                {{ formatDate(allocation.updatedAt) }}
              </p>
            </div>
          </div>
        </UCard>

        <!-- Subnet context -->
        <UCard v-if="subnet">
          <template #header>
            <h3 class="text-lg font-semibold">
              Subnet Context
            </h3>
          </template>

          <div class="grid grid-cols-1 gap-6 md:grid-cols-2">
            <div>
              <p class="text-sm font-medium text-muted">
                Subnet Network
              </p>
              <p class="mt-1 font-mono text-base">
                {{ subnet.cidrNotation }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Subnet Name
              </p>
              <p class="mt-1 text-base">
                {{ subnet.name || 'Unnamed' }}
              </p>
            </div>

            <div v-if="subnet.vlanId">
              <p class="text-sm font-medium text-muted">
                VLAN
              </p>
              <div class="mt-1">
                <UBadge color="info" variant="subtle">
                  VLAN {{ subnet.vlanId }}
                </UBadge>
              </div>
            </div>

            <div v-if="network">
              <p class="text-sm font-medium text-muted">
                Network Block
              </p>
              <UButton
                :to="`/networks/${network.id}`"
                :label="network.cidrNotation"
                variant="link"
                size="sm"
                class="h-auto p-0" />
            </div>

            <div v-if="subnet.description" class="md:col-span-2">
              <p class="text-sm font-medium text-muted">
                Subnet Description
              </p>
              <p class="mt-1 text-base">
                {{ subnet.description }}
              </p>
            </div>
          </div>
        </UCard>

        <!-- Quick actions -->
        <UCard>
          <template #header>
            <h3 class="text-lg font-semibold">
              Quick Actions
            </h3>
          </template>

          <div class="flex flex-wrap gap-3">
            <IpsUpdateModal
              :allocation="allocation"
              :subnet-label="subnet?.cidrNotation"
              @updated="loadAllocation">
              <template #default="{ open }">
                <UButton
                  label="Change Status"
                  icon="i-heroicons-arrow-path"
                  color="info"
                  variant="outline"
                  @click="open" />
              </template>
            </IpsUpdateModal>

            <UButton
              :to="`/subnets/${allocation.subnetId}`"
              label="View Subnet Details"
              icon="i-heroicons-squares-2x2"
              color="neutral"
              variant="outline" />

            <UButton
              v-if="network"
              :to="`/networks/${network.id}`"
              label="View Network Block"
              icon="i-heroicons-globe-alt"
              color="neutral"
              variant="outline" />

            <UButton
              :to="`/ips?subnetId=${allocation.subnetId}`"
              label="Other IPs in Subnet"
              icon="i-heroicons-arrows-right-left"
              color="neutral"
              variant="outline" />
          </div>
        </UCard>

        <!-- Network information -->
        <UCard>
          <template #header>
            <h3 class="text-lg font-semibold">
              Network Information
            </h3>
          </template>

          <div class="space-y-4">
            <div class="rounded-lg bg-elevated/50 p-4">
              <div class="grid grid-cols-1 gap-4 text-sm md:grid-cols-2">
                <div>
                  <span class="text-muted">IP Address:</span>
                  <span class="ml-2 font-mono font-medium">
                    {{ allocation.ipAddress }}
                  </span>
                </div>

                <div v-if="subnet">
                  <span class="text-muted">Subnet Mask:</span>
                  <span class="ml-2 font-mono font-medium">
                    /{{ subnet.cidr }}
                  </span>
                </div>

                <div v-if="statistics">
                  <span class="text-muted">Network:</span>
                  <span class="ml-2 font-mono font-medium">
                    {{ statistics.networkAddress }}
                  </span>
                </div>

                <div v-if="statistics">
                  <span class="text-muted">Broadcast:</span>
                  <span class="ml-2 font-mono font-medium">
                    {{ statistics.broadcastAddress }}
                  </span>
                </div>

                <div v-if="statistics">
                  <span class="text-muted">Usable Range:</span>
                  <span class="ml-2 font-mono font-medium">
                    {{ statistics.firstUsableIP }} - {{ statistics.lastUsableIP }}
                  </span>
                </div>

                <div v-if="statistics">
                  <span class="text-muted">Usable Addresses:</span>
                  <span class="ml-2 font-medium">
                    {{ statistics.usableIPs.toLocaleString() }}
                  </span>
                </div>
              </div>
            </div>

            <p class="text-sm text-muted">
              <strong>Note:</strong> this address is currently
              <strong>{{ allocation.status }}</strong> in the network.
            </p>
          </div>
        </UCard>
      </div>

      <!-- Not found -->
      <div v-else-if="notFound" class="py-12 text-center">
        <UIcon
          name="i-heroicons-exclamation-triangle"
          class="mx-auto mb-4 size-16 text-muted" />

        <p class="text-xl font-semibold">
          Allocation not found
        </p>

        <p class="mt-2 text-sm text-muted">
          This allocation does not exist, or the address has already been released.
        </p>

        <UButton
          to="/ips"
          class="mt-4"
          variant="outline"
          color="neutral"
          label="Back to IP Allocations" />
      </div>
    </template>
  </UDashboardPanel>
</template>
