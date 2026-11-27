import { act, fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { PlateController, useEditorRef, type PlateEditor } from 'platejs/react'
import * as promote from '@/components/layout/draft-promote'
import * as drafts from '@/components/layout/draft-thread'
import type { AgentProvider } from '@/features/agent/api/agent-providers-api'
import { chatValueToMarkdown } from '@/features/agent/composer/plate/chat-composer-serialization'
import type { ComposerSurface } from '@/features/agent/lib/composer-surface'

const claude: AgentProvider = {
  id: 'claude',
  displayName: 'Claude',
  icon: '<svg></svg>',
  connected: true,
  enabled: true,
  mcpEnabled: true,
  modelSelect: true,
  effortSelect: true,
  models: ['sonnet'],
  efforts: { sonnet: ['low', 'high'] },
  compaction: false,
  hasTerminal: true,
  hotswap: false,
  terminalStartHere: true,
}

const platform = vi.hoisted(() => ({ mobile: false }))

vi.mock('@/utils/platform', () => ({
  get IS_MOBILE() {
    return platform.mobile
  },
}))
vi.mock('@/features/agent/hooks/use-pane-providers', () => ({ usePaneProviders: () => [claude] }))

const grabbed: { editor?: PlateEditor } = {}
function GrabEditor() {
  grabbed.editor = useEditorRef()
  return null
}
const boxText = () => chatValueToMarkdown(grabbed.editor!.children as never).trim()
const type = (text: string) => act(async () => grabbed.editor!.tf.insertText(text))

const { DraftChatPane } = await import('@/features/agent/components/draft-chat-pane')

interface Drawn {
  isActive?: boolean
  surface?: ComposerSurface
  onDismiss?: () => void
}

function pane({ isActive = true, surface = 'pane', onDismiss }: Drawn = {}) {
  return (
    <PlateController>
      <DraftChatPane
        paneId="p1"
        chatId="draft-1"
        wsId="w1"
        hostId="local"
        isActive={isActive}
        surface={surface}
        belowOverlayHeader={false}
        onDismiss={onDismiss}
      />
      <GrabEditor />
    </PlateController>
  )
}

const box = () => screen.getByRole('textbox', { name: 'New thread' })
const start = () => screen.getByRole('button', { name: 'Start thread' })

beforeEach(() => {
  platform.mobile = false
  localStorage.clear()
  vi.restoreAllMocks()
})

describe('DraftChatPane', () => {
  it('draws the model chip inside the scope the chat pane styles it under', () => {
    render(pane())
    const chip = screen.getByRole('button', { name: /Agent:/ })
    expect(chip.closest('.agent-chat-pane')).not.toBeNull()
    expect(screen.getByRole('group', { name: 'New thread' })).toContainElement(chip)
  })

  it('shows GOAL, WHERE and KEEP until something is typed', async () => {
    render(pane())
    expect(screen.getByText('GOAL')).toBeInTheDocument()
    expect(screen.getByText('WHERE')).toBeInTheDocument()
    expect(screen.getByText('KEEP')).toBeInTheDocument()
    expect(start()).toBeDisabled()

    await type('fix the bug')

    expect(screen.queryByText('GOAL')).not.toBeInTheDocument()
    expect(start()).toBeEnabled()
  })

  it('keeps what was typed across a remount of the same draft', async () => {
    const first = render(pane())
    await type('fix the bug')
    first.unmount()

    render(pane())

    expect(boxText()).toBe('# fix the bug')
    expect(screen.queryByText('GOAL')).not.toBeInTheDocument()
  })

  it('dismisses on Escape only when nothing inside took the key', async () => {
    const onDismiss = vi.fn()
    render(pane({ surface: 'modal', onDismiss }))
    fireEvent.keyDown(box(), { key: 'Escape' })
    expect(onDismiss).toHaveBeenCalledOnce()

    fireEvent.click(screen.getByRole('button', { name: /Agent:/ }))
    fireEvent.keyDown(screen.getByPlaceholderText('Search models…'), { key: 'Escape' })

    expect(onDismiss).toHaveBeenCalledOnce()
  })

  it('picks a phrase and takes focus each time it becomes active', async () => {
    const random = vi.spyOn(Math, 'random').mockReturnValue(0)
    const view = render(pane())
    expect(await screen.findByText('What’s on your mind?')).toBeInTheDocument()
    expect(box()).toHaveFocus()

    await act(async () => view.rerender(pane({ isActive: false })))
    act(() => grabbed.editor!.tf.blur())
    expect(box()).not.toHaveFocus()
    random.mockReturnValue(0.999)
    await act(async () => view.rerender(pane()))

    expect(await screen.findByText('Got something broken?')).toBeInTheDocument()
    expect(box()).toHaveFocus()
  })

  it.each([
    ['leaves the phone keyboard down', true, false],
    ['puts the desktop caret in the box', false, true],
  ])('%s when it becomes active', async (_name, mobile, focused) => {
    platform.mobile = mobile
    const view = render(pane({ isActive: false }))
    act(() => grabbed.editor!.tf.blur())
    await act(async () => view.rerender(pane()))
    expect(document.activeElement === box()).toBe(focused)
  })

  it('gives a refused create its prompt back, ahead of what was typed meanwhile', async () => {
    vi.spyOn(drafts, 'draftOfPane').mockReturnValue({ draftId: 'd1' } as never)
    let refuse = () => {}
    vi.spyOn(promote, 'promoteDraftThread').mockImplementation(
      () => new Promise<void>((resolve) => (refuse = resolve)),
    )
    render(pane())
    await type('fix the bug')
    fireEvent.click(start())
    expect(boxText()).toBe('')

    await type('and add a test')
    await act(async () => refuse())

    expect(boxText()).toBe('# fix the bug\n\n# and add a test')
  })

  it('opens the new chat on its terminal from the strip, keeping the box as the chat’s draft', async () => {
    platform.mobile = true
    const spy = vi.spyOn(promote, 'promoteDraftThread').mockResolvedValue()
    render(pane())
    await type('fix the bug')
    expect(screen.getByRole('tab', { name: 'Chat' }).getAttribute('aria-selected')).toBe('true')
    await act(async () => {
      fireEvent.click(screen.getByRole('tab', { name: 'Terminal' }))
    })

    expect(spy).toHaveBeenCalledOnce()
    const [paneId, prompt, typedSince] = spy.mock.calls[0]!
    expect(paneId).toBe('p1')
    expect(prompt).toMatchObject({ presentation: 'terminal', text: '' })
    expect(typedSince()).toContain('fix the bug')
  })
})
