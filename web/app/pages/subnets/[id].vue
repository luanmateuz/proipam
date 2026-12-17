<script setup lang="ts">
import type { TableColumn } from '@nuxt/ui'
import type {
  AddressStatus,
  IPAllocation,
  IPAllocationsResponse,
  NetworkResponse,
  SubnetAddress,
  SubnetAddressesResponse,
  SubnetDetailResponse,
  SubnetDiscoveryResponse,
  SubnetResponse,
  SubnetStatistics
} from '~/types'

const api = useApi()

interface IPMapItem {
  address: string
  status: 'available' | 'assigned' | 'reserved' | 'network' | 'broadcast'
  hostname?: string
  allocationId?: number
}

const IP_MAP_MAX_ADDRESSES = 1024

const route = useRoute()
const toast = useToast()
const { getApiError, handleApiError } = useApiError()
const {
  formatUtilization,
  utilizationColor,
  utilizationTextClass
} = useUtilization()

const subnet = ref<SubnetResponse | null>(null)
const block = ref<NetworkResponse | null>(null)
const statistics = ref<SubnetStatistics | null>(null)
const allocations = ref<IPAllocation[]>([])
const ipMap = ref<IPMapItem[]>([])

const loading = ref(false)
const errorMessage = ref<string | null>(null)

// Tooltip state for the IP map
const tooltipVisible = ref(false)
const tooltipText = ref('')
const tooltipX = ref(0)
const tooltipY = ref(0)

// TODO: Fix GetSubnetStatistics.
const usage = computed(() => ({
  usableIPs: statistics.value?.usableIPs ?? 0,
  allocated: statistics.value?.allocatedIPs ?? 0,
  assigned: statistics.value?.assignedIPs ?? 0,
  reserved: statistics.value?.reservedIPs ?? 0,
  available: statistics.value?.availableIPs ?? 0,
  utilization: statistics.value?.utilization ?? 0
}))

// Address space table, backed by GET /subnets/:id/ips. Unlike the allocations
// list, this walks the whole space so available addresses show up.
const addresses = ref<SubnetAddress[]>([])
const addressesTotal = ref(0)
const loadingAddresses = ref(false)
const addressesError = ref<string | null>(null)

const addressPagination = ref({
  page: 1,
  // limit: 50
  limit: 10
})

// Discovery
const DISCOVERY_POLL_INTERVAL = 1000
const DISCOVERY_POLL_MAX_DELAY = 1000
const DISCOVERY_POLL_MAX_FAILURES = 6

const discovery = ref<SubnetDiscoveryResponse | null>(null)
const discoveryError = ref<string | null>(null)
const discoveryPollStopped = ref(false)
const startingDiscovery = ref(false)
let discoveryPoll: ReturnType<typeof setTimeout> | null = null
let discoveryPollFailures = 0

let disposed = false

const discoveryEnabled = computed(() => discovery.value?.enabled ?? false)
const discoveryTooltip = computed(() => {
  if (!discovery.value && discoveryError.value) {
    return 'The discovery status could not be loaded'
  }

  return discoveryEnabled.value
    ? 'Send an ICMP echo to every usable address'
    : 'Discovery is disabled, enable it with discovery.enabled'
})
const discoveryScan = computed(() => discovery.value?.scan ?? null)
const sweepRunning = computed(() => discoveryScan.value?.status === 'running')

const sweepProgress = computed(() => {
  const scan = discoveryScan.value

  if (!scan || scan.totalAddresses === 0) {
    return 0
  }

  return (scan.discoveredCount / scan.totalAddresses) * 100
})

// The endpoint has no status filter, so this narrows the current page only.
const addressStatusFilter = ref<AddressStatus | 'all' | 'unmanaged'>('all')

const addressStatusItems = [
  { value: 'all', label: 'All statuses' },
  { value: 'unmanaged', label: 'Unmanaged' },
  { value: 'available', label: 'Available' },
  { value: 'assigned', label: 'Assigned' },
  { value: 'reserved', label: 'Reserved' }
]

const visibleAddresses = computed(() => {
  if (addressStatusFilter.value === 'all') {
    return addresses.value
  }

  if (addressStatusFilter.value === 'unmanaged') {
    return addresses.value.filter(address => address.unmanaged)
  }

  return addresses.value.filter(
    address => address.status === addressStatusFilter.value
  )
})

const unmanagedOnPage = computed(
  () => addresses.value.filter(address => address.unmanaged).length
)

const addressColumns: TableColumn<SubnetAddress>[] = [
  { id: 'ipAddress', header: 'IP Address' },
  { id: 'status', header: 'Status' },
  // { id: 'network', header: 'Network' },
  { id: 'network', header: 'RTT' },
  { id: 'hostname', header: 'Hostname' },
  { id: 'macAddress', header: 'MAC Address' },
  { id: 'note', header: 'Note' },
  { id: 'actions', header: '' }
]

function addressStatusColor(status: AddressStatus) {
  switch (status) {
    case 'assigned':
      return 'success'
    case 'reserved':
      return 'warning'
    case 'network':
    case 'broadcast':
      return 'info'
    default:
      return 'neutral'
  }
}

function formatRtt(rttMs: number) {
  if (rttMs >= 10) {
    return `${Math.round(rttMs)} ms`
  }

  return `${rttMs.toFixed(1)} ms`
}

function formatDate(dateString: string) {
  if (!dateString) {
    return 'N/A'
  }

  return new Date(dateString).toLocaleString()
}

function ipToInt(ip: string): number {
  return ip
    .split('.')
    .reduce((accumulator, octet) => (accumulator * 256) + Number(octet), 0)
}

function intToIp(value: number): string {
  return [24, 16, 8, 0]
    .map(shift => (value >>> shift) & 255)
    .join('.')
}

watch(() => addressPagination.value.page, () => {
  loadAddresses()
})

onMounted(() => {
  loadSubnetData()
})

function reloadAll() {
  refreshSubnetData()
  loadAddresses()
}

// Stops polling when leaving the page, so a sweep does not keep a timer alive.
onUnmounted(() => {
  disposed = true
  cancelDiscoveryPoll()
})

function cancelDiscoveryPoll() {
  if (discoveryPoll !== null) {
    clearTimeout(discoveryPoll)
    discoveryPoll = null
  }
}

async function loadDiscovery(): Promise<boolean> {
  try {
    discovery.value = await api<SubnetDiscoveryResponse>(
      `/api/v1/subnets/${route.params.id}/discovery`
    )
    discoveryError.value = null

    return true
  } catch (error) {
    discoveryError.value = getApiError(error)?.message ?? 'Failed to load the discovery status'

    return false
  }
}

async function loadDiscoveryStatus() {
  if (!(await loadDiscovery())) {
    discoveryPollStopped.value = true
    return
  }

  if (sweepRunning.value) {
    scheduleDiscoveryPoll()
  }
}

function scheduleDiscoveryPoll(delay = DISCOVERY_POLL_INTERVAL) {
  cancelDiscoveryPoll()

  if (disposed) {
    return
  }

  discoveryPoll = setTimeout(pollDiscovery, delay)
}

async function pollDiscovery() {
  discoveryPoll = null

  const loaded = await loadDiscovery()

  if (disposed) {
    return
  }

  if (!loaded) {
    discoveryPollFailures++

    if (discoveryPollFailures >= DISCOVERY_POLL_MAX_FAILURES) {
      discoveryPollStopped.value = true
      return
    }

    scheduleDiscoveryPoll(
      Math.min(DISCOVERY_POLL_INTERVAL * 2 ** (discoveryPollFailures - 1), DISCOVERY_POLL_MAX_DELAY)
    )

    return
  }

  discoveryPollFailures = 0

  if (sweepRunning.value) {
    scheduleDiscoveryPoll()
    return
  }

  await loadAddresses()
}

function resumeDiscovery() {
  discoveryPollFailures = 0
  discoveryPollStopped.value = false
  scheduleDiscoveryPoll(0)
}

async function startDiscovery() {
  startingDiscovery.value = true

  try {
    discovery.value = await api<SubnetDiscoveryResponse>(
      `/api/v1/subnets/${route.params.id}/discovery`,
      { method: 'POST' }
    )

    discoveryError.value = null
    discoveryPollFailures = 0
    discoveryPollStopped.value = false

    toast.add({
      title: 'Discovery started',
      description: `Discovering ${discoveryScan.value?.totalAddresses ?? 0} addresses.`,
      color: 'info'
    })

    scheduleDiscoveryPoll()
  } catch (error) {
    handleApiError(error)
  } finally {
    startingDiscovery.value = false
  }
}

let addressesRequest = 0

async function loadAddresses() {
  const request = ++addressesRequest

  loadingAddresses.value = true
  addressesError.value = null

  try {
    const { page, limit } = addressPagination.value

    const response = await api<SubnetAddressesResponse>(
      `/api/v1/subnets/${route.params.id}/ips?page=${page}&limit=${limit}`
    )

    if (request !== addressesRequest) {
      return
    }

    addresses.value = response.addresses || []
    addressesTotal.value = response.total || 0
  } catch (error) {
    if (request !== addressesRequest) {
      return
    }

    addresses.value = []
    addressesTotal.value = 0
    addressesError.value
      = getApiError(error)?.message ?? 'Failed to load the address space'
  } finally {
    if (request === addressesRequest) {
      loadingAddresses.value = false
    }
  }
}

async function fetchSubnetData() {
  const id = route.params.id
  const response = await api<SubnetDetailResponse>(`/api/v1/subnets/${id}`)

  if (!response?.subnet) {
    throw new Error('API did not return subnet data')
  }

  const totalIPs = response.statistics?.totalIPs ?? 0
  const currentAllocations = totalIPs > 0 && totalIPs <= IP_MAP_MAX_ADDRESSES
    ? await loadAllocations(Number(id))
    : []

  subnet.value = response.subnet
  block.value = response.network ?? null
  statistics.value = response.statistics ?? null
  allocations.value = currentAllocations

  generateIPMap(response.subnet, currentAllocations, response.statistics)
}

async function refreshSubnetData() {
  try {
    await fetchSubnetData()
  } catch (error) {
    handleApiError(error)
  }
}

async function loadSubnetData() {
  loading.value = true
  errorMessage.value = null

  try {
    await fetchSubnetData()

    await Promise.all([loadAddresses(), loadDiscoveryStatus()])
  } catch (error) {
    subnet.value = null
    block.value = null
    statistics.value = null
    allocations.value = []
    ipMap.value = []

    errorMessage.value = getApiError(error)?.message ?? 'Failed to load subnet data'
  } finally {
    loading.value = false
  }
}

async function loadAllocations(subnetId: number): Promise<IPAllocation[]> {
  const pageSize = 100
  const collected: IPAllocation[] = []

  let page = 1
  let total = 0

  do {
    const response = await api<IPAllocationsResponse>(
      `/api/v1/ips?subnetId=${subnetId}&page=${page}&limit=${pageSize}`
    )

    const pageItems = response.allocations || []

    collected.push(...pageItems.map(summary => summary.allocation))
    total = response.total || 0
    page += 1

    if (pageItems.length === 0) {
      break
    }
  } while (collected.length < total)

  return collected
}

function generateIPMap(
  currentSubnet: SubnetResponse,
  currentAllocations: IPAllocation[],
  currentStatistics: SubnetStatistics | null
) {
  const totalIPs = currentStatistics?.totalIPs || 0

  // Rendering one square per address stops being useful past a /22.
  if (totalIPs === 0 || totalIPs > IP_MAP_MAX_ADDRESSES) {
    ipMap.value = []
    return
  }

  const allocationMap = new Map(
    currentAllocations.map(allocation => [allocation.ipAddress, allocation])
  )

  const base = ipToInt(currentSubnet.network)
  const map: IPMapItem[] = []

  for (let offset = 0; offset < totalIPs; offset++) {
    const address = intToIp(base + offset)
    const allocation = allocationMap.get(address)

    let status: IPMapItem['status'] = 'available'

    if (offset === 0) {
      status = 'network'
    } else if (offset === totalIPs - 1) {
      status = 'broadcast'
    } else if (allocation) {
      status = allocation.status
    }

    map.push({
      address,
      status,
      hostname: allocation?.hostname || '',
      allocationId: allocation?.id
    })
  }

  ipMap.value = map
}

function getIPColorClass(status: string): string {
  switch (status) {
    case 'assigned':
      return 'bg-green-500 hover:bg-green-600'
    case 'reserved':
      return 'bg-yellow-500 hover:bg-yellow-600'
    case 'network':
    case 'broadcast':
      return 'bg-blue-500 hover:bg-blue-600'
    default:
      return 'bg-gray-200 hover:bg-gray-300 dark:bg-gray-700 dark:hover:bg-gray-600'
  }
}

function handleIPClick(ip: IPMapItem) {
  if (ip.allocationId) {
    navigateTo(`/ips/${ip.allocationId}`)
  }
}

function showTooltip(ip: IPMapItem) {
  tooltipText.value = ip.hostname
    ? `${ip.address} - ${ip.hostname}`
    : `${ip.address} (${ip.status})`

  tooltipVisible.value = true
}

function updateTooltipPosition(event: MouseEvent) {
  tooltipX.value = event.clientX
  tooltipY.value = event.clientY
}

function hideTooltip() {
  tooltipVisible.value = false
}
</script>

<template>
  <UDashboardPanel id="subnet-details">
    <!-- Header -->
    <template #header>
      <UDashboardNavbar :title="subnet?.cidrNotation || 'Subnet Details'">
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
          <span class="font-semibold">Error loading subnet</span>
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
              @click="loadSubnetData" />
          </div>
        </template>
      </UAlert>

      <!-- Loading -->
      <div v-if="loading" class="flex h-64 items-center justify-center">
        <UIcon name="i-lucide-loader-circle" class="size-8 animate-spin" />
      </div>

      <!-- Subnet -->
      <div v-else-if="subnet">
        <!-- Actions -->
        <div class="mb-4 flex w-full justify-between gap-2">
          <UButton
to="/subnets"
icon="i-heroicons-arrow-left"
variant="outline"
color="neutral"
class="rounded-none" />

          <div class="flex gap-2">
            <SubnetsUpdateModal
:subnet="{
              id: subnet.id,
              name: subnet.name,
              network: subnet.network,
              cidr: subnet.cidr,
              vlanId: subnet.vlanId,
              description: subnet.description
            }"
@updated="refreshSubnetData" />

            <SubnetsDeleteModal :subnet-name="subnet.name || 'Unnamed'" />
          </div>
        </div>

        <!-- Subnet info -->
        <UCard class="mb-6">
          <template #header>
            <div class="flex items-center justify-between">
              <h3 class="text-lg font-semibold">
                Subnet Information
              </h3>

              <div class="flex items-center gap-2">
                <UBadge v-if="subnet.vlanId" color="info" variant="subtle">
                  VLAN {{ subnet.vlanId }}
                </UBadge>

                <UBadge color="secondary" variant="subtle">
                  {{ subnet.cidrNotation }}
                </UBadge>
              </div>
            </div>
          </template>

          <div class="grid grid-cols-1 gap-6 md:grid-cols-2">
            <div>
              <p class="text-sm font-medium text-muted">
                Name
              </p>
              <p class="mt-1 text-base">
                {{ subnet.name || 'Unnamed' }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Network
              </p>
              <p class="mt-1 font-mono text-base">
                {{ subnet.cidrNotation }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Network Block
              </p>
              <UButton
:to="`/networks/${subnet.networkId}`"
:label="block?.cidrNotation || 'View Block'"
variant="link"
                size="sm"
class="h-auto p-0" />
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                VLAN ID
              </p>
              <p class="mt-1 text-base">
                {{ subnet.vlanId ?? 'Not configured' }}
              </p>
            </div>

            <div class="md:col-span-2">
              <p class="text-sm font-medium text-muted">
                Description
              </p>
              <p class="mt-1 text-base">
                {{ subnet.description || 'No description' }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Network Address
              </p>
              <p class="mt-1 font-mono text-base">
                {{ statistics?.networkAddress ?? 'N/A' }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Broadcast Address
              </p>
              <p class="mt-1 font-mono text-base">
                {{ statistics?.broadcastAddress ?? 'N/A' }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                First Usable IP
              </p>
              <p class="mt-1 font-mono text-base">
                {{ statistics?.firstUsableIP ?? 'N/A' }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Last Usable IP
              </p>
              <p class="mt-1 font-mono text-base">
                {{ statistics?.lastUsableIP ?? 'N/A' }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Created At
              </p>
              <p class="mt-1 text-base">
                {{ formatDate(subnet.createdAt) }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Updated At
              </p>
              <p class="mt-1 text-base">
                {{ formatDate(subnet.updatedAt) }}
              </p>
            </div>
          </div>
        </UCard>

        <!-- Statistics -->
        <div class="mb-6 grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-4">
          <UCard>
            <div class="flex items-center gap-4">
              <!-- <UIcon name="i-heroicons-hashtag" class="size-6 text-info" /> -->
              <div>
                <p class="text-sm text-muted">
                  Total IPs
                </p>
                <p class="text-2xl font-bold">
                  {{ (statistics?.totalIPs ?? 0).toLocaleString() }}
                </p>
              </div>
            </div>
          </UCard>

          <UCard>
            <div class="flex items-center gap-4">
              <!-- <UIcon name="i-heroicons-check-circle" class="size-6 text-success" /> -->
              <div>
                <p class="text-sm text-muted">
                  Usable IPs
                </p>
                <p class="text-2xl font-bold">
                  {{ (statistics?.usableIPs ?? 0).toLocaleString() }}
                </p>
              </div>
            </div>
          </UCard>

          <UCard>
            <div class="flex items-center gap-4">
              <!-- <UIcon name="i-heroicons-computer-desktop" class="size-6 text-secondary" /> -->
              <div>
                <p class="text-sm text-muted">
                  Allocated
                </p>
                <p class="text-2xl font-bold">
                  {{ usage.allocated.toLocaleString() }}
                </p>
              </div>
            </div>
          </UCard>

          <UCard>
            <div class="flex items-center gap-4">
              <!-- <UIcon name="i-heroicons-circle-stack" class="size-6 text-warning" /> -->
              <div>
                <p class="text-sm text-muted">
                  Available
                </p>
                <p class="text-2xl font-bold">
                  {{ usage.available.toLocaleString() }}
                </p>
              </div>
            </div>
          </UCard>
        </div>

        <!-- IP map -->
        <UCard class="mb-6">
          <template #header>
            <div class="flex flex-wrap items-center justify-between gap-2">
              <h3 class="text-lg font-semibold">
                IP Address Map
              </h3>

              <div class="flex items-center gap-4 text-xs">
                <div class="flex items-center gap-1">
                  <div class="size-3 bg-gray-200 dark:bg-gray-700" />
                  <span>Available</span>
                </div>
                <div class="flex items-center gap-1">
                  <div class="size-3 bg-green-500" />
                  <span>Assigned</span>
                </div>
                <div class="flex items-center gap-1">
                  <div class="size-3 bg-yellow-500" />
                  <span>Reserved</span>
                </div>
                <div class="flex items-center gap-1">
                  <div class="size-3 bg-blue-500" />
                  <span>Network/Broadcast</span>
                </div>
              </div>
            </div>
          </template>

          <div v-if="ipMap.length > 0" class="space-y-2">
            <div class="relative flex flex-wrap gap-1">
              <div
v-for="ip in ipMap"
:key="ip.address"
:class="[
                'size-3 transition-transform hover:scale-150',
                ip.allocationId ? 'cursor-pointer' : 'cursor-default',
                getIPColorClass(ip.status)
              ]"
@click="handleIPClick(ip)"
@mouseenter="showTooltip(ip)"
@mousemove="updateTooltipPosition($event)"
                @mouseleave="hideTooltip" />

              <div
v-if="tooltipVisible"
class="pointer-events-none fixed z-50"
                :style="{ left: `${tooltipX}px`, top: `${tooltipY}px` }">
                <div
                  class="-mt-2 -translate-x-1/2 -translate-y-full rounded bg-inverted px-2 py-1 text-xs text-inverted shadow-lg">
                  {{ tooltipText }}
                </div>
              </div>
            </div>

            <p class="mt-2 text-sm text-muted">
              Showing {{ ipMap.length }} addresses. Click an allocated square to open it.
            </p>
          </div>

          <div v-else class="py-8 text-center text-muted">
            <UIcon name="i-heroicons-information-circle" class="mx-auto mb-2 size-8" />
            <p>
              The map is only drawn for subnets up to /22
              ({{ (statistics?.totalIPs ?? 0).toLocaleString() }} addresses here).
            </p>
          </div>
        </UCard>

        <!-- Utilization -->
        <UCard class="mb-6">
          <template #header>
            <h3 class="text-lg font-semibold">
              IP Address Utilization
            </h3>
          </template>

          <div class="grid grid-cols-1 gap-6 md:grid-cols-4">
            <div>
              <p class="text-sm font-medium text-muted">
                Assigned
              </p>
              <p class="mt-1 text-2xl font-bold text-success">
                {{ usage.assigned.toLocaleString() }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Reserved
              </p>
              <p class="mt-1 text-2xl font-bold text-warning">
                {{ usage.reserved.toLocaleString() }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Available
              </p>
              <p class="mt-1 text-2xl font-bold text-info">
                {{ usage.available.toLocaleString() }}
              </p>
            </div>

            <div>
              <p class="text-sm font-medium text-muted">
                Utilization
              </p>
              <p class="mt-1 text-2xl font-bold" :class="utilizationTextClass(usage.utilization)">
                {{ formatUtilization(usage.utilization) }}
              </p>
            </div>
          </div>

          <div class="mt-6">
            <div class="mb-2 flex items-center justify-between">
              <p class="text-sm font-medium text-muted">
                Progress
              </p>
              <span class="text-sm font-medium">
                {{ usage.allocated }} / {{ statistics?.usableIPs ?? 0 }}
              </span>
            </div>

            <UProgress
:model-value="usage.utilization"
:max="100"
:color="utilizationColor(usage.utilization)"
              size="md" />
          </div>
        </UCard>

        <!-- Address space -->
        <UCard class="mb-6" :ui="{ body: 'p-0 sm:p-0' }">
          <template #header>
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <h3 class="text-lg font-semibold">
                  IP Address Space
                </h3>
                <p class="mt-1 text-sm text-muted">
                  Every address in {{ subnet.cidrNotation }}, including the
                  available ones.
                </p>
              </div>

              <div class="flex flex-wrap items-center gap-2">
                <USelectMenu
v-model="addressStatusFilter"
:items="addressStatusItems"
label-key="label"
                  value-key="value"
size="sm"
class="w-[170px]" />

                <UButton
:to="`/ips?subnetId=${subnet.id}`"
label="Allocations only"
color="neutral"
variant="outline"
                  size="sm" />

                <UTooltip :text="discoveryTooltip">
                  <UButton
label="Run discovery"
icon="i-lucide-radio"
color="neutral"
variant="outline"
size="sm"
                    :disabled="!discoveryEnabled || sweepRunning"
:loading="startingDiscovery || sweepRunning"
                    @click="startDiscovery" />
                </UTooltip>

                <IpsAddModal :subnet-id="subnet.id" @created="reloadAll">
                  <template #default="{ open }">
                    <UButton
label="Allocate IP"
icon="i-heroicons-plus"
size="sm"
@click="open" />
                  </template>
                </IpsAddModal>
              </div>

            </div>

            <!-- Sweep in progress -->
            <div v-if="sweepRunning && discoveryScan" class="mt-3 rounded-lg bg-elevated/50 px-3 py-2">
              <div class="mb-2 flex items-center gap-2">
                <UIcon name="i-lucide-loader-circle" class="size-4 animate-spin text-info" />
                <span class="text-sm text-muted">Pinging {{ discoveryScan.discoveredCount }} of {{
                  discoveryScan.totalAddresses }}
                  addresses, {{ discoveryScan.respondedCount }} answered so far.</span>
              </div>

              <UProgress
:model-value="sweepProgress"
:max="100"
color="info"
size="sm" />
            </div>

            <!-- Failed sweep -->
            <div
v-else-if="discoveryScan?.status === 'failed'"
              class="mt-3 flex flex-wrap items-center gap-2 rounded-lg bg-elevated/50 px-3 py-2">
              <UIcon name="i-heroicons-exclamation-triangle" class="size-4 text-error" />
              <span class="text-sm text-muted">
                The last discovery sweep failed: {{ discoveryScan.error }}
              </span>
            </div>

            <!-- Stored evidence -->
            <div
v-else-if="discovery?.lastDiscoveredAt"
              class="mt-3 flex flex-wrap items-center gap-2 rounded-lg bg-elevated/50 px-3 py-2">
              <UIcon name="i-lucide-radio" class="size-4 text-info" />
              <span class="text-sm text-muted">
                Last discovery {{ formatDate(discovery.lastDiscoveredAt) }}: {{ discovery.respondedCount }} of {{
                  discoveryScan?.totalAddresses
                }} ip addresses answered.
              </span>

              <UBadge
v-if="unmanagedOnPage > 0"
color="error"
variant="subtle"
size="sm">
                {{ unmanagedOnPage }} unmanaged on this page
              </UBadge>
            </div>

            <!-- Discovery status could not be loaded -->
            <div v-if="discoveryError" class="mt-3 flex flex-wrap items-center gap-2 bg-elevated/50 px-3 py-2">
              <UIcon
:name="discoveryPollStopped ? 'i-heroicons-exclamation-triangle' : 'i-lucide-loader-circle'"
                :class="discoveryPollStopped ? 'size-4 text-error' : 'size-4 animate-spin text-warning'" />
              <span v-if="discoveryPollStopped" class="text-sm text-muted">
                Could not load the discovery status: {{ discoveryError }}
              </span>
              <span v-else class="text-sm text-muted">
                Could not update the discovery status, trying again...
              </span>

              <UButton
v-if="discoveryPollStopped"
label="Try again"
icon="i-heroicons-arrow-path"
color="neutral"
                variant="ghost"
size="sm"
@click="resumeDiscovery" />
            </div>
          </template>

          <!-- Error -->
          <UAlert
v-if="addressesError"
color="error"
variant="soft"
class="m-4">
            <template #title>
              <span class="font-semibold">Error loading the address space</span>
            </template>

            <template #description>
              <div class="space-y-2">
                <p>{{ addressesError }}</p>

                <UButton
color="error"
variant="soft"
size="sm"
icon="i-heroicons-arrow-path"
label="Try Again"
                  @click="loadAddresses" />
              </div>
            </template>
          </UAlert>

          <UTable
v-else
:data="visibleAddresses"
:columns="addressColumns"
:loading="loadingAddresses"
            empty="No addresses match this filter on the current page."
class="w-full">
            <template #ipAddress-cell="{ row }">
              <span class="font-mono font-medium">
                {{ row.original.ipAddress }}
              </span>
            </template>

            <template #status-cell="{ row }">
              <div class="flex items-center gap-1">
                <UBadge :color="addressStatusColor(row.original.status)" variant="subtle" size="sm">
                  {{ row.original.status }}
                </UBadge>

                <UTooltip v-if="row.original.unmanaged" text="Answers on the network but is not registered">
                  <UBadge color="error" variant="subtle" size="sm">unmanaged</UBadge>
                </UTooltip>
              </div>
            </template>

            <template #network-cell="{ row }">
              <span v-if="!row.original.discovery" class="text-sm text-muted">
                -
              </span>

              <UTooltip
v-else-if="row.original.discovery.responded"
                :text="`Answered in ${formatRtt(row.original.discovery.rttMs)}, discovered ${formatDate(row.original.discovery.discoveredAt)}`">
                <span class="flex items-center gap-1 text-sm">
                  <UIcon name="i-lucide-radio" class="size-4 text-success" />
                  {{ formatRtt(row.original.discovery.rttMs) }}
                </span>
              </UTooltip>

              <UTooltip
v-else
                :text="`No answer when discovered ${formatDate(row.original.discovery.discoveredAt)}. A firewall host looks the same.`">
                <span class="flex items-center gap-1 text-sm text-muted">
                  <UIcon name="i-lucide-radio-slash" class="size-4" />
                  silent
                </span>
              </UTooltip>
            </template>

            <template #hostname-cell="{ row }">
              <span class="text-sm">
                {{ row.original.allocation?.hostname || '-' }}
              </span>
            </template>

            <template #macAddress-cell="{ row }">
              <span class="font-mono text-sm">
                {{ row.original.allocation?.macAddress || '-' }}
              </span>
            </template>

            <template #note-cell="{ row }">
              <span class="text-sm">
                {{ row.original.allocation?.note || '-' }}
              </span>
            </template>

            <template #actions-cell="{ row }">
              <div class="flex justify-end gap-1">
                <!-- Allocated: open the allocation -->
                <UButton
v-if="row.original.allocation"
:to="`/ips/${row.original.allocation.id}`"
                  icon="i-heroicons-arrow-right"
color="neutral"
variant="ghost"
size="sm" />

                <!-- Available: allocate this exact address -->
                <IpsAddModal
v-else-if="row.original.status === 'available'"
:subnet-id="subnet.id"
                  :ip-address="row.original.ipAddress"
@created="reloadAll">
                  <template #default="{ open }">
                    <UButton
label="Allocate"
icon="i-heroicons-plus"
color="primary"
variant="ghost"
size="sm"
                      @click="open" />
                  </template>
                </IpsAddModal>
              </div>
            </template>
          </UTable>

          <!-- Pagination -->
          <div
v-if="!addressesError && addressesTotal > addressPagination.limit"
            class="flex flex-wrap items-center justify-between gap-2 border-t border-default px-4 py-3">
            <div class="text-sm text-muted">
              Showing {{ Math.min(((addressPagination.page - 1) * addressPagination.limit) + 1, addressesTotal) }}
              to {{ Math.min(addressPagination.page * addressPagination.limit, addressesTotal) }}
              of {{ addressesTotal.toLocaleString() }} addresses
            </div>

            <UPagination
:page="addressPagination.page"
:items-per-page="addressPagination.limit"
              :total="addressesTotal"
:sibling-count="1"
              @update:page="(newPage: number) => (addressPagination.page = newPage)" />
          </div>
        </UCard>
      </div>

      <!-- Not found -->
      <div v-else-if="!errorMessage" class="py-12 text-center">
        <UIcon name="i-heroicons-exclamation-triangle" class="mx-auto mb-4 size-16 text-muted" />

        <p class="text-xl font-semibold">
          Subnet not found
        </p>

        <p class="mt-2 text-sm text-muted">
          The subnet you're looking for doesn't exist or has been deleted.
        </p>

        <UButton
to="/subnets"
class="mt-4"
variant="outline"
color="neutral"
label="Back to Subnets" />
      </div>
    </template>
  </UDashboardPanel>
</template>
