import type { AuditAction, AuditResourceType } from '~/types'

export const auditActionLabels: Record<AuditAction, string> = {
  create: 'Create',
  update: 'Update',
  delete: 'Delete',
  discovery_start: 'Discovery start',
  discovery_finish: 'Discovery finish'
}

export const auditResourceLabels: Record<AuditResourceType, string> = {
  organization: 'Organization',
  network: 'Network',
  subnet: 'Subnet',
  ip: 'IP',
  admin: 'Administrator'
}

export function auditActionLabel(action: AuditAction): string {
  return auditActionLabels[action] ?? action
}

export function auditResourceLabel(resourceType: AuditResourceType): string {
  return auditResourceLabels[resourceType] ?? resourceType
}

export function auditActionColor(action: AuditAction) {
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
