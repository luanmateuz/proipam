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

export interface Subnet {
  id: number
  networkId: number
  name: string
  network: string
  cidr: number
  cidrNotation: string
  description: string
  vlanId: number
  createdAt: string
  updatedAt: string
}

export interface SubnetsResponse {
  subnets: Subnet[]
  total: number
}
