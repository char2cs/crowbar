import { cssColorToHex } from '@/lib/styling/css-color'

export interface NativePalette {
  surface: string
  raised: string
  text: string
  secondaryText: string
  brandLight: string
  brandDark: string
  sidebar: {
    text: string
    brand: string
    brandText: string
  } | null
}

export function colorOf(host: Element, name: string): string {
  const raw = getComputedStyle(host).getPropertyValue(name).trim()
  const probe = document.createElement('span')
  probe.style.color = raw
  host.append(probe)
  const resolved = getComputedStyle(probe).color
  probe.remove()
  return cssColorToHex(resolved || raw) ?? (resolved || raw)
}

const HEX_RADIX = 16
const CHANNEL_OFFSETS = [1, 3, 5]
const LUMA_WEIGHTS = [0.299, 0.587, 0.114]
const LIGHT_THRESHOLD = 128

const isLight = (hex: string) => {
  const channels = CHANNEL_OFFSETS.map((at) => Number.parseInt(hex.slice(at, at + 2), HEX_RADIX))
  const luma = channels.reduce((sum, channel, i) => sum + channel * LUMA_WEIGHTS[i], 0)
  return luma > LIGHT_THRESHOLD
}

function readSidebarPalette(): NativePalette['sidebar'] {
  const probe = document.createElement('div')
  probe.className = 'chrome-surface'
  document.body.append(probe)
  const text = colorOf(probe, '--foreground')
  const sidebar =
    text.startsWith('#') && isLight(text)
      ? {
          text,
          brand: colorOf(probe, '--primary'),
          brandText: colorOf(probe, '--primary-foreground'),
        }
      : null
  probe.remove()
  return sidebar
}

export function readNativePalette(): NativePalette {
  const root = document.documentElement
  return {
    surface: colorOf(root, '--background'),
    raised: colorOf(root, '--muted'),
    text: colorOf(root, '--foreground'),
    secondaryText: colorOf(root, '--muted-foreground'),
    brandLight: colorOf(root, '--brand-light'),
    brandDark: colorOf(root, '--brand-dark'),
    sidebar: readSidebarPalette(),
  }
}
