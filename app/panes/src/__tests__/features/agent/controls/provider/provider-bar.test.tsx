import { fireEvent, render, screen } from '@testing-library/react'
import { setPointer } from '@/__tests__/__fixtures__/shell/set-pointer'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'
import { ProviderBar } from '@/features/agent/controls/provider/provider-bar'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

beforeEach(() => {
  resetChatStore()
  writeChat({ id: 'c1', permissionLevel: 'trusted' })
})
afterEach(() => {
  setPointer('fine')
})

const provider: AgentProvider = {
  id: 'provider-b',
  displayName: 'Provider B',
  icon: '',
  connected: true,
  enabled: true,
  mcpEnabled: true,
  modelSelect: false,
  effortSelect: false,
  compaction: false,
  hasTerminal: true,
  hotswap: false,
  terminalStartHere: false,
}

const telemetry: AgentTelemetry = {
  observedAt: '2026-09-09T00:00:00Z',
  source: 'callback',
  context: { usedPercent: 61 },
}

function renderBar(props: Partial<React.ComponentProps<typeof ProviderBar>> = {}) {
  return render(
    <ProviderBar
      provider={provider}
      providers={[provider]}
      model=""
      effort=""
      telemetry={telemetry}
      onSelectionChange={vi.fn()}
      {...props}
    />,
  )
}

const permission = { wsId: 'w1', chatId: 'c1', levels: ['guarded', 'trusted'] as const }

describe('ProviderBar', () => {
  it('passes onCompact through to the context pill’s Compact item', () => {
    const onCompact = vi.fn()
    renderBar({ onCompact })

    fireEvent.click(screen.getByTestId('agent-context-gauge'))
    fireEvent.click(screen.getByRole('menuitem', { name: 'Compact conversation' }))
    expect(onCompact).toHaveBeenCalledTimes(1)
  })

  it('leaves the pill a plain report when the caller offers no onCompact', () => {
    renderBar({})
    expect(screen.getByTestId('agent-context-gauge').tagName).toBe('SPAN')
  })

  it.each([
    ['chip for a mouse, at its scale', 'fine', 1, false],
    ['row without the chip for fingers, at theirs', 'coarse', 0, true],
  ] as const)('draws the %s', (_name, pointer, chips, touch) => {
    setPointer(pointer)
    const levels = [...permission.levels]
    const { container } = renderBar({ permission: { ...permission, levels } })
    expect(screen.queryAllByTestId('chat-permission-level-chip')).toHaveLength(chips)
    expect(container.querySelector('.underbar')?.hasAttribute('data-touch')).toBe(touch)
  })

  it('centres a view switch between the model chip and the pill', () => {
    const { container } = renderBar({ viewSwitch: <button>switch</button> })
    const [left, mid, right] = Array.from(container.querySelector('.underbar')?.children ?? [])
    expect(left).not.toContainElement(screen.getByText('switch'))
    expect(mid).toContainElement(screen.getByText('switch'))
    expect(right).toContainElement(screen.getByTestId('agent-context-gauge'))
  })

  it('names compaction at the right of the line only while it runs', () => {
    const { rerender } = renderBar({ compacting: true })
    expect(screen.getByText('Compacting…')).toBeInTheDocument()
    rerender(
      <ProviderBar
        provider={provider}
        providers={[provider]}
        model=""
        effort=""
        telemetry={telemetry}
        onSelectionChange={vi.fn()}
      />,
    )
    expect(screen.queryByText('Compacting…')).not.toBeInTheDocument()
  })

  it('keeps the context pill, unreported and warning, while compacting with no telemetry', () => {
    renderBar({ telemetry: null, compacting: true })
    const pill = screen.getByTestId('agent-context-gauge')
    expect(pill).toHaveTextContent(/^context$/)
    expect(pill).toHaveAttribute('data-level', 'warn')
    expect(screen.getByText('Compacting…')).toBeInTheDocument()
  })

  it('draws the pill for any provider, unreported until it reports', () => {
    renderBar({ telemetry: null })
    expect(screen.getByTestId('agent-context-gauge')).toHaveTextContent(/^context$/)
  })

  it('passes reportedModel through to the selection cluster unchanged', () => {
    const selectableProvider: AgentProvider = {
      ...provider,
      modelSelect: true,
      models: ['model-a'],
    }
    renderBar({
      provider: selectableProvider,
      providers: [selectableProvider],
      reportedModel: 'Model X 4.5',
    })
    expect(screen.getByTestId('agent-selection-picker')).toHaveTextContent('Model X 4.5')
  })

  it.each([
    { pointer: 'coarse' as const, isShown: true },
    { pointer: 'fine' as const, isShown: false },
  ])('says where the thread works with a $pointer pointer: $isShown', ({ pointer, isShown }) => {
    setPointer(pointer)
    renderBar({ place: 'crowbar' })
    expect(screen.queryByText('crowbar') !== null).toBe(isShown)
  })
})
