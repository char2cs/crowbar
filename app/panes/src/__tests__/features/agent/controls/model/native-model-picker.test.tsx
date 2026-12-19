import { render } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/controls/native-model-picker.test.tsx
import type { NativeModelPicker as NativeModelPickerState } from '@/features/window/native-chrome/types/sheet/native-model-picker'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { NativeModelPicker } from '@/features/agent/controls/model/native-model-picker'
=======
import type { NativeModelPicker as NativeModelPickerState } from '@/features/window/native-chrome/types/sheet/native-model-picker'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import { NativeModelPicker } from '@/features/agent/controls/model/native-model-picker'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/controls/model/native-model-picker.test.tsx
import * as bridge from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/types/chrome/native-chrome-intent'
import { provider } from '@/__tests__/__fixtures__/agent-chat'

const claude = provider('claude', 'Claude', {
  modelSelect: true,
  effortSelect: true,
  models: ['sonnet', 'opus'],
  efforts: { sonnet: ['low', 'high'], opus: ['low', 'medium', 'high'] },
}) as AgentProvider

const permission = {
  options: [{ value: 'guarded' as const, label: 'Guarded', description: 'Asks first.' }],
  level: 'guarded' as const,
  onPick: vi.fn(),
}

let listener: ((intent: NativeChromeIntent) => void) | null = null
let pushed: Mock<(picker: NativeModelPickerState) => void>

beforeEach(() => {
  listener = null
  pushed = vi.fn<(picker: NativeModelPickerState) => void>()
  vi.spyOn(bridge, 'setNativeModelPicker').mockImplementation(pushed)
  vi.spyOn(bridge, 'onNativeChromeIntent').mockImplementation((cb) => {
    listener = cb
    return () => void (listener = null)
  })
})
afterEach(() => vi.restoreAllMocks())

function mount(over: Partial<React.ComponentProps<typeof NativeModelPicker>> = {}) {
  const handlers = { onSelectionChange: vi.fn(), onClose: vi.fn() }
  const view = render(
    <NativeModelPicker
      open
      providers={[claude]}
      provider={claude}
      model="opus"
      effort="high"
      permission={permission}
      {...handlers}
      {...over}
    />,
  )
  return { ...handlers, ...view }
}

describe('NativeModelPicker', () => {
  it('hands the native sheet the models, the current pick, its efforts and permission levels', () => {
    mount()
    const sheet = pushed.mock.calls.at(-1)?.[0]
    expect(sheet).toMatchObject({
      open: true,
      selected: { providerId: 'claude', modelId: 'opus' },
      efforts: ['low', 'medium', 'high'],
      effort: 'high',
      permission: { level: 'guarded' },
    })
    expect(sheet?.providers[0]?.models.map((m) => m.id)).toEqual(['sonnet', 'opus'])
  })

  it('has nothing selected, and no levels, before a model is chosen', () => {
    mount({ model: '', effort: '', permission: undefined })
    expect(pushed.mock.calls.at(-1)?.[0]).toMatchObject({
      selected: null,
      effort: null,
      permission: null,
    })
  })

  it('says nothing while closed, and clears the sheet when it closes', () => {
    const { rerender, ...rest } = mount({ open: false })
    expect(pushed).not.toHaveBeenCalled()
    expect(listener).toBeNull()
    rerender(
      <NativeModelPicker
        open
        providers={[claude]}
        provider={claude}
        model="opus"
        effort=""
        onSelectionChange={rest.onSelectionChange}
        onClose={rest.onClose}
      />,
    )
    rerender(
      <NativeModelPicker
        open={false}
        providers={[claude]}
        provider={claude}
        model="opus"
        effort=""
        onSelectionChange={rest.onSelectionChange}
        onClose={rest.onClose}
      />,
    )
    expect(pushed.mock.calls.at(-1)?.[0]).toMatchObject({ open: false, providers: [] })
  })

  it.each([
    {
      name: 'picking a model keeps the effort it offers and closes the sheet',
      intent: { type: 'selectModel', providerId: 'claude', modelId: 'sonnet' },
      selected: ['claude', 'sonnet', 'high'],
      closes: true,
    },
    {
      name: 'picking a model whose levels lack the current effort falls back to its first',
      intent: { type: 'selectModel', providerId: 'claude', modelId: 'sonnet' },
      effort: 'medium',
      selected: ['claude', 'sonnet', 'low'],
      closes: true,
    },
    {
      name: 'picking a model of an unknown provider changes nothing',
      intent: { type: 'selectModel', providerId: 'ghost', modelId: 'x' },
      selected: null,
      closes: false,
    },
    {
      name: 'choosing an effort changes only the effort',
      intent: { type: 'setEffort', effort: 'low' },
      selected: ['claude', 'opus', 'low'],
      closes: false,
    },
    {
      name: 'closing the sheet closes the picker',
      intent: { type: 'closeModelPicker' },
      selected: null,
      closes: true,
    },
  ] as {
    name: string
    intent: NativeChromeIntent
    effort?: string
    selected: string[] | null
    closes: boolean
  }[])('$name', ({ intent, effort, selected, closes }) => {
    const view = mount({ effort: effort ?? 'high' })
    listener?.(intent)
    expect(view.onSelectionChange.mock.calls).toEqual(selected ? [selected] : [])
    expect(view.onClose).toHaveBeenCalledTimes(closes ? 1 : 0)
  })

  it('passes a permission pick to its handler', () => {
    mount()
    listener?.({ type: 'setPermissionLevel', level: 'guarded' })
    expect(permission.onPick).toHaveBeenCalledWith('guarded')
  })
})
