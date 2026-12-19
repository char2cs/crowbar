import { useEffect, useEffectEvent, useState } from 'react'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { PermissionLevel } from '@/features/agent/api/provider/permission-level'
import {
  onNativeChromeIntent,
  setNativeModelPicker,
} from '@/features/window/native-chrome/native-chrome-bridge'
<<<<<<< HEAD:app/panes/src/features/agent/controls/native-model-picker.tsx
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/chrome/native-chrome-intent'
import type { NativeModelPicker as NativeModelPickerState } from '@/features/window/native-chrome/types/sheet/native-model-picker'
import { effortLevelsFor, resolveEffort } from '@/features/agent/controls/model/agent-selection-efforts'
=======
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/chrome/native-chrome-intent'
import type { NativeModelPicker as NativeModelPickerState } from '@/features/window/native-chrome/types/sheet/native-model-picker'
import { effortLevelsFor, resolveEffort } from '@/features/agent/controls/model/agent-selection-efforts'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/controls/model/native-model-picker.tsx

const ICON_PX = 60

type ProviderIcons = Record<string, string | null>

interface NativeModelPickerProps {
  open: boolean
  providers: AgentProvider[]
  provider: AgentProvider | undefined
  model: string
  effort: string
  permission?: {
    options: { value: PermissionLevel; label: string; description: string }[]
    level: PermissionLevel | ''
    onPick: (level: PermissionLevel) => void
  }
  onSelectionChange: (provider: string, model: string, effort: string) => void
  onClose: () => void
}

const CLOSED: NativeModelPickerState = {
  open: false,
  providers: [],
  selected: null,
  efforts: [],
  effort: null,
  permission: null,
}

function drawIcon(image: HTMLImageElement): string | null {
  const canvas = document.createElement('canvas')
  canvas.width = ICON_PX
  canvas.height = ICON_PX
  const context = canvas.getContext('2d')
  if (!context) return null
  context.drawImage(image, 0, 0, ICON_PX, ICON_PX)
  return canvas.toDataURL('image/png')
}

function rasterize(svg: string): Promise<string | null> {
  return new Promise((resolve) => {
    const image = new Image()
    image.onload = () => resolve(drawIcon(image))
    image.onerror = () => resolve(null)
    image.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`
  })
}

async function loadIcons(key: string): Promise<ProviderIcons> {
  const pairs = JSON.parse(key) as [string, string][]
  const entries = await Promise.all(
    pairs.map(async ([id, svg]) => [id, svg ? await rasterize(svg) : null] as const),
  )
  return Object.fromEntries(entries)
}

function useProviderIcons(providers: AgentProvider[]): ProviderIcons {
  const [icons, setIcons] = useState<ProviderIcons>({})
  const key = JSON.stringify(providers.map((p) => [p.id, p.icon ?? '']))
  useEffect(() => {
    const controller = new AbortController()
    void loadIcons(key).then((loaded) => controller.signal.aborted || setIcons(loaded))
    return () => controller.abort()
  }, [key])
  return icons
}

function providerEntry(p: AgentProvider, icons: ProviderIcons) {
  return {
    id: p.id,
    name: p.displayName,
    icon: icons[p.id] ?? null,
    fallbackIcon: 'Robot',
    models: (p.models ?? []).map((m) => ({ id: m, name: m })),
  }
}

function snapshot(
  props: Pick<
    NativeModelPickerProps,
    'open' | 'providers' | 'provider' | 'model' | 'effort' | 'permission'
  > & { icons: ProviderIcons },
): NativeModelPickerState {
  const { open, providers, icons, provider, model, effort, permission } = props
  return {
    open,
    providers: providers.map((p) => providerEntry(p, icons)),
    selected: provider && model ? { providerId: provider.id, modelId: model } : null,
    efforts: effortLevelsFor(provider, model),
    effort: effort || null,
    permission:
      permission && permission.options.length > 0
        ? { levels: permission.options, level: permission.level }
        : null,
  }
}

function selectModel(
  props: NativeModelPickerProps,
  intent: Extract<NativeChromeIntent, { type: 'selectModel' }>,
) {
  const target = props.providers.find((p) => p.id === intent.providerId)
  if (!target) return
  const effort = resolveEffort(target, intent.modelId, props.effort)
  props.onSelectionChange(target.id, intent.modelId, effort)
  props.onClose()
}

function dispatchIntent(intent: NativeChromeIntent, props: NativeModelPickerProps) {
  switch (intent.type) {
    case 'selectModel':
      return selectModel(props, intent)
    case 'setEffort':
      return props.onSelectionChange(props.provider?.id ?? '', props.model, intent.effort)
    case 'setPermissionLevel':
      return props.permission?.onPick(intent.level)
    case 'closeModelPicker':
      return props.onClose()
  }
}

export function NativeModelPicker(props: NativeModelPickerProps) {
  const { open, providers, provider, model, effort, permission } = props
  const icons = useProviderIcons(providers)

  useEffect(() => {
    if (!open) return
    setNativeModelPicker(snapshot({ open, providers, icons, provider, model, effort, permission }))
  }, [open, providers, icons, provider, model, effort, permission])

  useEffect(() => {
    if (!open) return
    return () => setNativeModelPicker(CLOSED)
  }, [open])

  const onIntent = useEffectEvent((intent: NativeChromeIntent) => dispatchIntent(intent, props))
  useEffect(() => {
    if (!open) return
    return onNativeChromeIntent(onIntent)
  }, [open])
  return null
}
