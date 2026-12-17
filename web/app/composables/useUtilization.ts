export type UtilizationColor = 'success' | 'info' | 'warning' | 'error'

/**
 * Utilization thresholds, the highest first. The dashboard lists the subnets from the
 * warning threshold up as nearly full, the same 75% the API uses.
 */
const thresholds: { from: number, color: UtilizationColor }[] = [
  { from: 90, color: 'error' },
  { from: 75, color: 'warning' },
  { from: 50, color: 'info' },
  { from: 0, color: 'success' }
]

// Written out in full, so Tailwind finds the class names in the source.
const textClasses: Record<UtilizationColor, string> = {
  success: 'text-success',
  info: 'text-info',
  warning: 'text-warning',
  error: 'text-error'
}

/**
 * Single source of truth for utilization display.
 */
export function useUtilization() {
  function formatUtilization(utilization: number | null | undefined): string {
    return `${(utilization ?? 0).toFixed(1)}%`
  }

  function utilizationColor(
    utilization: number | null | undefined
  ): UtilizationColor {
    const value = utilization ?? 0

    return thresholds.find(threshold => value >= threshold.from)?.color ?? 'success'
  }

  function utilizationTextClass(
    utilization: number | null | undefined
  ): string {
    return textClasses[utilizationColor(utilization)]
  }

  return {
    formatUtilization,
    utilizationColor,
    utilizationTextClass
  }
}
