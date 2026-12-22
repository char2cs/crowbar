import { fireEvent, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'
import type { AgentTelemetry } from '@/features/agent/api/usage/agent-telemetry'
import { ProviderBar } from '@/features/agent/controls/provider/provider-bar'
import { resetChatStore, writeChat } from '@/__tests__/__fixtures__/chat/agent-chat'

const platform = vi.hoisted(() => ({ mobile: false }))
vi.mock('@/lib/shell/platform', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/shell/platform')>()),
  get IS_MOBILE() {
    return platform.mobile
  },
}))
beforeEach(() => {
  resetChatStore()
  writeChat({ id: 'c1', permissionLevel: 'trusted' })
})
afterEach(() => {
  platform.mobile = false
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

  it.each([
    {
      name: 'leaves the pill a plain report when the caller offers no onCompact',
      mobile: false,
      over: {},
      check: (pill: HTMLElement) => expect(pill.tagName).toBe('SPAN'),
    },
    {
      name: 'draws the same context pill on the phone, short',
      mobile: true,
      over: { onCompact: vi.fn() },
      check: (pill: HTMLElement) => expect(pill).toHaveTextContent(/^61%$/),
    },
  ])('$name', ({ mobile, over, check }) => {
    platform.mobile = mobile
    renderBar(over)
    check(screen.getByTestId('agent-context-gauge'))
  })

  it('draws the permission chip on the desktop only', () => {
    renderBar({
      permission: { ...permission, levels: [...permission.levels] },
    })
    expect(screen.getByTestId('chat-permission-level-chip')).toHaveTextContent('Trusted')
    platform.mobile = true
    document.body.innerHTML = ''
    renderBar({
      permission: { ...permission, levels: [...permission.levels] },
    })
    expect(screen.queryByTestId('chat-permission-level-chip')).not.toBeInTheDocument()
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

  it('draws the row at the touch scale on the phone only', () => {
    const desktop = renderBar().container.querySelector('.underbar')
    expect(desktop).not.toHaveAttribute('data-touch')
    platform.mobile = true
    const phone = renderBar().container.querySelector('.underbar')
    expect(phone).toHaveAttribute('data-touch')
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
})
