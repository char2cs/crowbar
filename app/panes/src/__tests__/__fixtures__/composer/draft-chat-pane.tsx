import { act, fireEvent, render, screen } from '@testing-library/react'
import { vi } from 'vitest'
import * as drafts from '@/components/layout/draft/draft-thread'
import * as starts from '@/components/layout/draft/draft-start'
import { PlateController, useEditorRef, type PlateEditor } from 'platejs/react'
import { provider } from '@/__tests__/__fixtures__/chat/agent-chat'
import { seedChatPaneRecord } from '@/__tests__/__fixtures__/panes/view-state'
import { pushedFlow } from '@/__tests__/__fixtures__/composer/flow-source'
import { NO_DRAFT } from '@/entries/document/draft-target'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { DraftChatPane } from '@/features/agent/pane/draft-chat-pane'
import { chatValueToMarkdown } from '@/features/agent/composer/plate/shape/chat-composer-serialization'
import type { ComposerSurface } from '@/features/agent/lib/selection/composer-surface'

export const grabbed: { editor?: PlateEditor } = {}
function GrabEditor() {
  grabbed.editor = useEditorRef()
  return null
}
export const boxText = () => chatValueToMarkdown(grabbed.editor!.children as never).trim()
export const type = (text: string) => act(async () => grabbed.editor!.tf.insertText(text))
export const pressSend = (keys: KeyboardEventInit = { metaKey: true }) =>
  act(async () => {
    Object.defineProperty(box(), 'isContentEditable', { value: true, configurable: true })
    return fireEvent.keyDown(box(), { key: 'Enter', ...keys })
  })
export const pipKeys = { metaKey: true, shiftKey: true }

interface Drawn {
  isActive?: boolean
  isVisible?: boolean
  surface?: ComposerSurface
  onDismiss?: () => void
  onHeight?: (height: number) => void
}

export function pane({
  isActive = true,
  isVisible = true,
  surface = 'pane',
  onDismiss,
  onHeight,
}: Drawn = {}) {
  return (
    <PlateController>
      <DraftChatPane
        paneId="p1"
        chatId="draft-1"
        wsId="w1"
        hostId="local"
        isActive={isActive}
        isVisible={isVisible}
        surface={surface}
        belowOverlayHeader={false}
        onDismiss={onDismiss}
        onHeight={onHeight}
      />
      <GrabEditor />
    </PlateController>
  )
}

export const box = () =>
  document.querySelector<HTMLElement>('[contenteditable][aria-label="New thread"]')!
export const start = () => screen.getByRole('button', { name: 'Start thread' })
export const choose = (...files: File[]) =>
  fireEvent.change(screen.getByLabelText('Attach files'), { target: { files } })
export const notes = () => new File(['x'], 'a.txt')
export const pasteEvent = (image?: File, text = '') =>
  act(async () => {
    Object.defineProperty(box(), 'isContentEditable', { value: true, configurable: true })
    const items = image ? [{ type: image.type, getAsFile: () => image }] : []
    fireEvent.paste(box(), { clipboardData: { items, files: [], getData: () => text } })
  })
export const png = () => new File(['x'], 'image.png', { type: 'image/png' })
export const listed = (name: string) => screen.queryAllByRole('button', { name: `Remove ${name}` })

export function holdCreate() {
  const draft = {
    paneId: 'p1',
    draftId: 'draft-1',
    spaceId: 's1',
    folderId: '',
    parentThreadId: '',
    mode: 'new',
  }
  vi.spyOn(drafts, 'draftOfPane').mockReturnValue(draft as never)
  let finish = () => {}
  const created = vi
    .spyOn(starts, 'startDraftThread')
    .mockImplementation(() => new Promise<void>((resolve) => (finish = resolve)))
  const accept = (chatId: string) => act(async () => created.mock.calls[0]![0].onCreated?.(chatId))
  return { created, accept, finish: () => act(async () => finish()) }
}

export async function sendThenPark() {
  const create = holdCreate()
  const first = render(pane())
  await type('fix the bug')
  fireEvent.click(start())
  first.unmount()
  return create
}

export const paste = (text: string) =>
  act(async () =>
    grabbed.editor!.tf.insertData({
      getData: (kind: string) => (kind === 'text/plain' ? text : ''),
      types: ['text/plain'],
      files: [],
      items: [],
    } as never),
  )

export const morningThenAnyDraw = () => {
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(new Date(2026, 10, 25, 9))
  const random = vi.spyOn(Math, 'random').mockReturnValue(0.999)
  random.mockReturnValueOnce(0.5).mockReturnValueOnce(0)
}

export const asked = {
  question: 'What should happen, and when?',
  badge: { icon: 'tree-structure', label: 'New workflow' },
  submits: true,
}

export const UNAVAILABLE =
  'This flow isn’t available, so nothing can be sent. Check that its extension is on.'

export function drawFlow(flow: typeof asked | null | 'untold' = asked) {
  const field = { id: 'n', label: 'Branch', kind: { kind: 'text' as const }, required: false }
  seedChatPaneRecord(windowPaneStore, 'p1', 'draft-1', null)
  const target = { ...NO_DRAFT, spaceId: 's1', flow: { ext: 'workflow', id: 'new' } }
  windowPaneStore.getState().paneActions.holdDraftTarget('draft-1', target)
  useFooterFeed.setState({ footers: [{ extensionId: 'git', fields: [field], submit: 'git.go' }] })
  const push = pushedFlow(flow === 'untold' ? undefined : flow)
  return { push, ...render(pane({ surface: 'modal', onDismiss: vi.fn() })) }
}

export const lines = async (broke: 'insertBreak' | 'insertSoftBreak') => {
  await type('fix the bug')
  await act(async () => grabbed.editor!.tf[broke]())
  await type('details')
}

export const agent = provider('agent-a', 'Agent A', {
  ...{ modelSelect: true, effortSelect: true, hotswap: false, terminalStartHere: true },
  ...{ models: ['m1'], efforts: { m1: ['low', 'high'] }, permissionLevels: ['guarded', 'trusted'] },
})

export const branchName = {
  id: 'name',
  label: 'Branch name',
  kind: { kind: 'text' as const },
  required: false,
}
