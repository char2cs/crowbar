import type { DeviceTrait } from '@/sdk/around/device-trait'
import type { SafeArea } from '@/sdk/around/safe-area'
import type { PaneClient } from '@/sdk/pane/pane-client'
import { useDeviceTraits } from '@/lib/shell/device-traits'

const TRAIT_ATTRIBUTES: Partial<Record<DeviceTrait, string>> = {
  increasedContrast: 'data-increased-contrast',
  boldText: 'data-bold-text',
  reducedMotion: 'data-reduced-motion',
}

function applySafeArea(root: HTMLElement, safeArea: SafeArea): void {
  Object.entries(safeArea).forEach(([side, points]) =>
    root.style.setProperty(`--safe-${side}`, `${points}px`),
  )
}

function applyTraits(root: HTMLElement, traits: DeviceTrait[]): void {
  const held = new Set<string>(traits)
  Object.entries(TRAIT_ATTRIBUTES).forEach(([trait, attribute]) =>
    root.toggleAttribute(attribute, held.has(trait)),
  )
}

export function followSurroundings(client: Pick<PaneClient, 'onSurroundings'>): () => void {
  const root = document.documentElement
  return client.onSurroundings(({ safeArea, traits }) => {
    useDeviceTraits.setState({ traits })
    applySafeArea(root, safeArea)
    applyTraits(root, traits)
  })
}
