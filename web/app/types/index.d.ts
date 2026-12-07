export interface Organization {
  id: number
  name: string
  code: string
  description: string
  contact: string
  active: boolean
  createdAt: string
  updatedAt: string
}

export interface OrganizationsResponse {
  organizations: Organization[]
  total: number
}

export interface Network {
  id: number
  organizationId: number
  network: string
  cidr: number
  description: string
  tags: string[]
  createdAt: string
  updatedAt: string
}

export interface NetworkResponse {
  id: number
  organizationId: number
  network: string
  cidr: number
  cidrNotation: string
  broadcastAddress: string
  description: string
  tags: string[]
  createdAt: string
  updatedAt: string
}

export interface NetworkSummaryResponse {
  network: NetworkResponse
  totalIPs: number
  usableIPs: number
  allocatedIPs: number
  availableIPs: number
  subnetCount: number
  utilization: number
}

export interface NetworksListResponse {
  networks: NetworkSummaryResponse[]
  total: number
}

export interface Subnet {
  id: number
  networkId: number
  name: string
  network: string
  cidr: number
  cidrNotation: string
  description: string
  vlanId: number | null
  createdAt: string
  updatedAt: string
}

export interface SubnetResponse {
  id: number
  networkId: number
  name: string
  network: string
  cidr: number
  cidrNotation: string
  description: string
  // vlanId: number | null
  vlanId: number
  createdAt: string
  updatedAt: string
}

export interface SubnetStatistics {
  totalIPs: number
  usableIPs: number
  allocatedIPs: number
  availableIPs: number
  reservedIPs: number
  assignedIPs: number
  utilization: number
  networkAddress: string
  broadcastAddress: string
  firstUsableIP: string
  lastUsableIP: string
}

export interface SubnetDetailResponse {
  subnet: SubnetResponse
  network: NetworkResponse
  statistics: SubnetStatistics
}

export interface SubnetSummaryResponse {
  subnet: SubnetResponse
  totalIPs: number
  usableIPs: number
  allocatedIPs: number
  availableIPs: number
  utilization: number
}

export interface SubnetsResponse {
  subnets: SubnetSummaryResponse[]
  total: number
}

/** Mirrors entity.AllocationStatus. The backend only accepts these two values. */
export type AllocationStatus = 'assigned' | 'reserved'

export interface IPAllocation {
  id: number
  subnetId: number
  ipAddress: string
  macAddress: string
  status: AllocationStatus
  hostname: string
  note: string
  createdAt: string
  updatedAt: string
}

export interface IPAllocationSummary {
  allocation: IPAllocation
  subnet: SubnetResponse
}

export interface IPAllocationsResponse {
  allocations: IPAllocationSummary[]
  total: number
}

/** Response of GET /ips/:id, which also resolves the parent subnet and network. */
export interface IPAllocationDetailResponse {
  allocation: IPAllocation
  subnet: SubnetResponse
  network: NetworkResponse
}

/**
 * Status of one address in a subnet's space. Extends the two persisted
 * allocation statuses with the three the backend computes: only assigned and
 * reserved addresses exist as rows.
 */
export type AddressStatus =
  | 'assigned'
  | 'reserved'
  | 'available'
  | 'network'
  | 'broadcast'

export interface IPDiscovery {
  responded: boolean
  rttMs: number
  discoveredAt: string
}

export interface SubnetAddress {
  ipAddress: string
  status: AddressStatus
  /** Null for available, network and broadcast addresses. */
  allocation: IPAllocation | null
  discovery: IPDiscovery | null
  unmanaged: boolean
}

export type DiscoveryScanStatus = 'running' | 'completed' | 'failed'

export interface DiscoveryScan {
  status: DiscoveryScanStatus
  totalAddresses: number
  discoveredCount: number
  respondedCount: number
  startedAt: string
  finishedAt: string | null
  error?: string
}

/** Response of GET and POST /subnets/:id/discovery. */
export interface SubnetDiscoveryResponse {
  subnet: SubnetResponse
  enabled: boolean
  scan: DiscoveryScan | null
  discoveredCount: number
  respondedCount: number
  lastDiscoveredAt: string | null
}

/** Response of GET /subnets/:id/addresses. */
export interface SubnetAddressesResponse {
  subnet: SubnetResponse
  addresses: SubnetAddress[]
  /** The size of the subnet, not the number of stored allocations. */
  total: number
  page: number
  limit: number
}

/** Response of GET /auth/status, public. */
export interface AuthStatusResponse {
  enabled: boolean
}

/** Session token returned by POST /auth/login and PUT /auth/password. */
export interface SessionResponse {
  token: string
  expiresAt: string
}

/** Response of GET /auth/admin. The API token itself is never returned here. */
export interface AdminResponse {
  username: string
  defaultPassword: boolean
  apiToken: { createdAt: string } | null
}

/** Response of POST /auth/api-token. The token is shown once and never again. */
export interface APITokenResponse {
  token: string
  createdAt: string
}

/** Mirrors entity.AuditAction. */
export type AuditAction =
  | 'create'
  | 'update'
  | 'delete'
  | 'discovery_start'
  | 'discovery_finish'

/** Mirrors entity.AuditResourceType. */
export type AuditResourceType = 'organization' | 'network' | 'subnet' | 'ip' | 'admin'

/** How the author authenticated. none: authentication disabled or the command line. */
export type AuditCredential = 'session' | 'api' | 'none'

/** An event of GET /audit, without the snapshots. */
export interface AuditEvent {
  id: number
  occurredAt: string
  /** The administrator username, anonymous or cli. */
  actor: string
  credential: AuditCredential
  action: AuditAction
  resourceType: AuditResourceType
  resourceId: number
}

/** Response of GET /audit/:id. A snapshot that does not apply is null. */
export interface AuditEventDetail extends AuditEvent {
  before: Record<string, unknown> | null
  after: Record<string, unknown> | null
}

/** Response of GET /audit, the most recent event first. */
export interface AuditEventsResponse {
  events: AuditEvent[]
  total: number
  page: number
  limit: number
}

/** Totals of GET /dashboard, added up over every subnet. utilization is in percent. */
export interface DashboardTotals {
  organizations: number
  networks: number
  subnets: number
  allocations: number
  usableIPs: number
  assignedIPs: number
  reservedIPs: number
  availableIPs: number
  utilization: number
}

/** The occupation of a subnet, computed like GET /subnets/:id. */
export interface DashboardSubnetUsage {
  id: number
  networkId: number
  name: string
  cidrNotation: string
  usableIPs: number
  allocatedIPs: number
  availableIPs: number
  utilization: number
}

export interface DashboardCapacity {
  /** The 10 most used subnets, the most used first. */
  topSubnets: DashboardSubnetUsage[]
  /** Every subnet at or above 75%, the most used first. */
  nearFull: DashboardSubnetUsage[]
}

export interface DashboardUnmanagedSubnet {
  id: number
  name: string
  cidrNotation: string
  unmanaged: number
}

export interface DashboardStaleSubnet {
  id: number
  name: string
  cidrNotation: string
  /** null when the subnet was never swept. */
  lastSweepAt: string | null
}

export interface DashboardDiscovery {
  enabled: boolean
  unmanaged: number
  unmanagedSubnets: DashboardUnmanagedSubnet[]
  /** Empty when discovery is disabled. */
  staleSubnets: DashboardStaleSubnet[]
}

export interface DashboardDayCount {
  /** YYYY-MM-DD in the time zone of the server. */
  date: string
  count: number
}

export interface DashboardActivity {
  /** The 10 most recent audit events. */
  recent: AuditEvent[]
  /** The last 30 days, the oldest first, with zero on days without events. */
  perDay: DashboardDayCount[]
}

/** Response of GET /dashboard. */
export interface DashboardResponse {
  totals: DashboardTotals
  capacity: DashboardCapacity
  discovery: DashboardDiscovery
  activity: DashboardActivity
}