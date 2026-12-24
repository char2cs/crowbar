import { act, createElement, createRef } from 'react'
import { render } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { seedChatPaneRecord } from '@/__tests__/__fixtures__/panes/view-state'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { readDraft, writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import {
  holdDraftFiles,
  useDraftFilesStore,
} from '@/features/agent/composer/draft/persist/draft-file'
import { pickForDraft, useDraftPickStore } from '@/features/agent/composer/draft/persist/draft-pick'
import { ChatMarkdownEditor } from '@/features/agent/composer/plate/editor/chat-markdown-editor'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { toastManager } from '@/lib/interaction/toast-manager'

const { sendPrompt, setChatPermissionLevel, uploadDraftFiles } = vi.hoisted(() => ({
  sendPrompt: vi.fn(),
  setChatPermissionLevel: vi.fn(),
  uploadDraftFiles: vi.fn(),
}))
vi.mock('@/features/agent/stores/outbox/chat-outbox', () => ({
  sendPrompt,
  recordCarriedPrompt: vi.fn(),
  dropCarriedPrompt: vi.fn(),
}))
vi.mock('@/features/agent/api/chat/agent-chat-commands', () => ({ setChatPermissionLevel }))
vi.mock('@/features/agent/composer/attach/upload-draft-files', () => ({ uploadDraftFiles }))

import {
  draftLanding,
  draftOfPane,
  finishDraftThread,
  showSentThread,
  useDraftSendingStore,
} from '@/components/layout/draft/draft-thread'
import type { DraftSpec } from '@/components/layout/draft/draft-spec'

const draft: DraftSpec = {
  paneId: 'p-gone',
  draftId: 'd1',
  spaceId: 's1',
  folderId: '',
  parentThreadId: '',
  mode: 'new',
}
const prompt = { text: 'hello', provider: 'claude', model: '', effort: '' }
const files = [new File(['x'], 'a.txt')]
const held: DraftSpec = { ...draft, paneId: 'pane-1' }

let calls: string[] = []

beforeEach(() => {
  calls = []
  localStorage.clear()
  resetWindowPaneStoreForTests()
  useDraftFilesStore.setState({}, true)
  useDraftSendingStore.setState({}, true)
  vi.restoreAllMocks()
  sendPrompt.mockReset().mockImplementation(() => {
    calls.push('send')
    return { ok: true }
  })
  setChatPermissionLevel.mockReset().mockImplementation(async () => void calls.push('level'))
  uploadDraftFiles.mockReset().mockImplementation(async (_ws, _chat, chosen: File[]) => {
    if (chosen.length === 0) return []
    calls.push('upload')
    return ['[a.txt](ref)']
  })
})

function watchLeave(): void {
  pickForDraft(held.draftId, { model: 'sonnet' })
  const stop = useDraftPickStore.subscribe((picks) => {
    if (picks[held.draftId]) return
    calls.push('leave')
    stop()
  })
}

function sendFromPane(chatId: string): void {
  seedChatPaneRecord(windowPaneStore, held.paneId, held.draftId, null)
  showSentThread(held, chatId, { text: 'hello', presentation: 'chat' })
}

describe('finishDraftThread', () => {
  it('sends the first prompt as it is when the draft staged no level', async () => {
    await finishDraftThread(draft, 'c1', prompt, () => '')
    expect(setChatPermissionLevel).not.toHaveBeenCalled()
    expect(sendPrompt).toHaveBeenCalledWith('c1', 'c1', { ...prompt, acceptsDuring: [] })
  })

  it('writes the staged level to the new chat before the first prompt can start the agent', async () => {
    let landed = () => {}
    setChatPermissionLevel.mockReturnValue(new Promise<void>((resolve) => (landed = resolve)))
    const finished = finishDraftThread(
      draft,
      'c1',
      { ...prompt, permissionLevel: 'trusted' },
      () => '',
    )
    await vi.waitFor(() =>
      expect(setChatPermissionLevel).toHaveBeenCalledWith('c1', 'c1', 'trusted'),
    )
    expect(sendPrompt).not.toHaveBeenCalled()
    landed()
    await finished
    expect(sendPrompt).toHaveBeenCalledWith('c1', 'c1', { ...prompt, acceptsDuring: [] })
  })

  it('moves the pane to the new chat even when the hand-over throws', async () => {
    sendFromPane('c1')
    sendPrompt.mockImplementation(() => {
      throw new Error('broken')
    })

    await expect(finishDraftThread(held, 'c1', prompt, () => '')).rejects.toThrow('broken')

    expect(windowPaneStore.getState().panes[held.paneId]?.chatId).toBe('c1')
    expect(useDraftSendingStore.getState().c1).toBe(false)
    expect(readDraft('c1')).toBe('hello')
  })

  it('moves the pane with the placement the draft asked for', () => {
    seedChatPaneRecord(windowPaneStore, held.paneId, held.draftId, null)

    showSentThread(held, 'c1', { text: 'hello', presentation: 'chat', placement: 'pip' })

    expect(windowPaneStore.getState().panes[held.paneId]).toMatchObject({
      chatId: 'c1',
      placement: 'pip',
    })
  })

  it('keeps the placement out of the first prompt', async () => {
    await finishDraftThread(draft, 'c1', { ...prompt, placement: 'pip' }, () => '')
    expect(sendPrompt).toHaveBeenCalledWith('c1', 'c1', { ...prompt, acceptsDuring: [] })
  })

  it('queues the prompt behind the permission write before leaving the draft', async () => {
    watchLeave()
    await finishDraftThread(held, 'c1', { ...prompt, permissionLevel: 'trusted' }, () => '')
    expect(calls).toEqual(['level', 'send', 'leave'])
  })

  it('uploads to the new chat, sends the links with the prompt, then leaves the draft', async () => {
    watchLeave()
    holdDraftFiles(held.draftId, files)

    await finishDraftThread(held, 'c1', { ...prompt, files }, () => 'and more')

    expect(uploadDraftFiles).toHaveBeenCalledWith('c1', 'c1', files)
    expect(sendPrompt).toHaveBeenCalledWith('c1', 'c1', {
      ...prompt,
      text: 'hello\n\n[a.txt](ref)',
      acceptsDuring: [],
    })
    expect(calls).toEqual(['upload', 'send', 'leave'])
    expect(readDraft('c1')).toBe('and more')
    expect(useDraftFilesStore.getState()[held.draftId]).toEqual([])
    expect(useDraftPickStore.getState()[held.draftId]).toBeUndefined()
  })

  it('keeps the words in storage while the upload is open, and clears them once accepted', async () => {
    let uploaded = () => {}
    uploadDraftFiles.mockImplementation(
      () => new Promise<string[]>((resolve) => (uploaded = () => resolve(['[a.txt](ref)']))),
    )

    const finished = finishDraftThread(held, 'c1', { ...prompt, files }, () => '')

    expect(readDraft('c1')).toBe('hello')
    uploaded()
    await finished
    expect(sendPrompt).toHaveBeenCalledOnce()
    expect(readDraft('c1')).toBe('')
  })

  const holdUpload = () => {
    let release = () => {}
    uploadDraftFiles.mockImplementation(
      () => new Promise<string[]>((resolve) => (release = () => resolve([]))),
    )
    return () => release()
  }

  it('locks the new chat’s composer for the hand-over, and unlocks it before leaving', async () => {
    const release = holdUpload()
    pickForDraft(held.draftId, { model: 'sonnet' })
    const lockedAtLeave: unknown[] = []
    const stop = useDraftPickStore.subscribe((picks) => {
      if (picks[held.draftId]) return
      lockedAtLeave.push(useDraftSendingStore.getState().c1)
      stop()
    })

    const finished = finishDraftThread(held, 'c1', { ...prompt, files }, () => '')

    expect(useDraftSendingStore.getState().c1).toBe(true)
    release()
    await finished
    expect(lockedAtLeave).toEqual([false])
  })

  it('keeps text already in the new chat’s draft, behind the prompt until it is sent', async () => {
    const release = holdUpload()
    writeDraft('c1', 'typed first')

    const finished = finishDraftThread(held, 'c1', { ...prompt, files }, () => '')

    expect(readDraft('c1')).toBe('hello\n\ntyped first')
    release()
    await finished
    expect(readDraft('c1')).toBe('typed first')
  })

  it('clears a sent prompt from an open composer that writes it back differently', async () => {
    const release = holdUpload()
    const box = createRef<ChatMarkdownEditorHandle>()
    render(
      createElement(ChatMarkdownEditor, {
        ref: box,
        persistAs: 'c1',
        placeholder: '',
        ariaLabel: 'Message',
        onShapeChange: () => {},
        onKeyDown: () => {},
      }),
    )
    const text = 'one\n\n\n\ntwo'

    let finished = Promise.resolve()
    act(() => void (finished = finishDraftThread(held, 'c1', { ...prompt, text, files }, () => '')))

    expect(box.current!.getMarkdown()).toContain('two')
    expect(box.current!.getMarkdown()).not.toBe(text)
    await act(async () => {
      release()
      await finished
    })
    expect(box.current!.getMarkdown().trim()).toBe('')
  })

  const uploadFails = () => {
    uploadDraftFiles.mockRejectedValue(new Error('refused'))
    vi.spyOn(console, 'error').mockImplementation(() => {})
  }
  const tooLarge = () => {
    sendPrompt.mockReturnValue({ ok: false, error: 'This prompt is too large to submit.' })
  }
  const terminal = { ...prompt, presentation: 'terminal' as const, text: '' }

  it.each([
    {
      behaviour:
        'keeps the words in the new chat’s composer and sends nothing when an upload fails',
      arrange: uploadFails,
      from: held,
      first: prompt,
      kept: 'hello\n\nand more',
      toast: { title: 'Could not attach that file' },
    },
    {
      behaviour: 'keeps the words even when the pane left the draft before the upload failed',
      arrange: uploadFails,
      from: draft,
      first: prompt,
      kept: 'hello\n\nand more',
      toast: { title: 'Could not attach that file' },
    },
    {
      behaviour: 'keeps a prompt the links made too large to send',
      arrange: tooLarge,
      from: held,
      first: prompt,
      kept: 'hello\n\n[a.txt](ref)\n\nand more',
      toast: { description: 'This prompt is too large to submit.' },
    },
    {
      behaviour: 'puts the links in the terminal chat’s draft',
      arrange: () => {},
      from: held,
      first: terminal,
      kept: 'and more\n\n[a.txt](ref)',
      toast: null,
    },
  ])('$behaviour', async ({ arrange, from, first, kept, toast }) => {
    arrange()
    const added = vi.spyOn(toastManager, 'add')

    await finishDraftThread(from, 'c1', { ...first, files }, () => 'and more')

    expect(readDraft('c1')).toBe(kept)
    expect(added.mock.calls.map(([shown]) => shown)).toEqual(
      toast ? [expect.objectContaining(toast)] : [],
    )
  })

  it('sends nothing when an upload fails or the chat opens on its terminal', async () => {
    uploadFails()
    watchLeave()
    await finishDraftThread(held, 'c1', { ...prompt, files }, () => '')
    await finishDraftThread(draft, 'c2', { ...terminal, files }, () => '')

    expect(sendPrompt).not.toHaveBeenCalled()
    expect(calls).toEqual(['leave'])
  })

  it('opens on the terminal without sending when the draft chose it', async () => {
    const terminal = { ...prompt, presentation: 'terminal' as const }
    await finishDraftThread(draft, 'c1', terminal, () => '')
    expect(sendPrompt).not.toHaveBeenCalled()
    expect(draftLanding(terminal).presentation).toBe('terminal')
    expect(draftLanding(prompt).presentation).toBe('chat')
  })
})

describe('draftOfPane', () => {
  const target = { spaceId: 's1', folderId: 'f1', parentThreadId: 't1', mode: 'import' } as const

  it.each([
    [
      'a pane showing a draft in a space',
      'draft-1',
      target,
      { ...target, paneId: 'p1', draftId: 'draft-1' },
    ],
    ['a pane showing no chat', null, target, null],
    ['a draft that names no space', 'draft-1', { ...target, spaceId: '' }, null],
  ])('reads %s', (_name, chatId, draftTarget, expected) => {
    resetWindowPaneStoreForTests()
    if (chatId) seedChatPaneRecord(windowPaneStore, 'p1', chatId, null)
    windowPaneStore.getState().paneActions.holdDraftTarget(chatId ?? 'draft-1', draftTarget)
    expect(draftOfPane('p1')).toEqual(expected)
  })
})

describe('finishDraftThread with its text carried by the create', () => {
  it('sends nothing when only the create carried the prompt', async () => {
    await finishDraftThread(draft, 'c1', { ...prompt, text: '' }, () => '')
    expect(sendPrompt).not.toHaveBeenCalled()
  })
})
