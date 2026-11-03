type UtilizationColor = 'success' | 'info' | 'warning' | 'error'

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

    if (value >= 90) {
      return 'error'
    }

    if (value >= 75) {
      return 'warning'
    }

    if (value >= 50) {
      return 'info'
    }

    return 'success'
  }

  function utilizationTextClass(
    utilization: number | null | undefined
  ): string {
    const value = utilization ?? 0

    if (value >= 90) {
      return 'text-error'
    }

    if (value >= 75) {
      return 'text-warning'
    }

    if (value >= 50) {
      return 'text-info'
    }

    return 'text-success'
  }

  return {
    formatUtilization,
    utilizationColor,
    utilizationTextClass
  }
}
