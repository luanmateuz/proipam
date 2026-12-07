import type { UtilizationColor } from './useUtilization'

export interface ChartTheme {
  dark: boolean
  primary: string
  success: string
  info: string
  warning: string
  error: string
  text: string
  muted: string
  border: string
  surface: string
}

const variables = {
  primary: '--ui-primary',
  success: '--ui-success',
  info: '--ui-info',
  warning: '--ui-warning',
  error: '--ui-error',
  text: '--ui-text',
  muted: '--ui-text-muted',
  border: '--ui-border',
  surface: '--ui-bg-elevated'
} as const

let probe: CanvasRenderingContext2D | null = null

/**
 * Turns any CSS color into rgba(). The canvas of ECharts does not understand var(), and
 * its own color parser does not read the oklch() colors of Tailwind 4, so the browser
 * paints the color on a 1x1 canvas and the pixel is read back.
 */
function toRgba(color: string): string {
  probe ??= document.createElement('canvas').getContext('2d', { willReadFrequently: true })

  if (!probe || !color) {
    return color
  }

  probe.clearRect(0, 0, 1, 1)
  probe.fillStyle = '#000'
  probe.fillStyle = color
  probe.fillRect(0, 0, 1, 1)

  const [red, green, blue, alpha] = probe.getImageData(0, 0, 1, 1).data

  return `rgba(${red}, ${green}, ${blue}, ${((alpha ?? 255) / 255).toFixed(2)})`
}

function readTheme(dark: boolean): ChartTheme {
  const style = getComputedStyle(document.documentElement)
  const read = (name: string) => toRgba(style.getPropertyValue(name).trim())

  return {
    dark,
    primary: read(variables.primary),
    success: read(variables.success),
    info: read(variables.info),
    warning: read(variables.warning),
    error: read(variables.error),
    text: read(variables.text),
    muted: read(variables.muted),
    border: read(variables.border),
    surface: read(variables.surface)
  }
}

/**
 * The Nuxt UI colors for the charts, read again when the color mode changes.
 */
export function useChartTheme() {
  const colorMode = useColorMode()
  const { utilizationColor } = useUtilization()

  const theme = shallowRef<ChartTheme>(readTheme(colorMode.value === 'dark'))

  // The dark class is set on <html> after the change, so the variables are read on the
  // next tick.
  watch(() => colorMode.value, async (mode) => {
    await nextTick()
    theme.value = readTheme(mode === 'dark')
  })

  /** The chart color of a utilization, with the thresholds of useUtilization. */
  function utilizationChartColor(utilization: number | null | undefined): string {
    const color: UtilizationColor = utilizationColor(utilization)

    return theme.value[color]
  }
    
  /** Tooltip colors that follow the color mode. */
  const tooltip = computed(() => ({
    backgroundColor: theme.value.surface,
    borderColor: theme.value.border,
    textStyle: { color: theme.value.text }
  }))

  return {
    theme,
    tooltip,
    utilizationChartColor
  }
}
