import * as drafts from '@/components/layout/draft/draft-thread'
import * as starts from '@/components/layout/draft/draft-start'
import { vi } from 'vitest'
import { useFooterFeed } from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import { act, fireEvent, screen } from '@testing-library/react'
import { PlateController, useEditorRef, type PlateEditor } from 'platejs/react'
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

export function offerTrees() {
  const value = [{ value: 'tree', label: 'this worktree', enabled: true }]
  const field = {
    id: 'where',
    label: 'Where',
    kind: { kind: 'select' as const, value: { kind: 'fixed' as const, value } },
    required: false,
  }
  useFooterFeed.setState({ footers: [{ extensionId: 'git', fields: [field], submit: 'git.go' }] })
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
