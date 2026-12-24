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

const { sendPrompt, uploadDraftFiles } = vi.hoisted(() => ({
  sendPrompt: vi.fn(),
  uploadDraftFiles: vi.fn(),
}))
vi.mock('@/features/agent/stores/outbox/chat-outbox', () => ({
  sendPrompt,
  recordCarriedPrompt: vi.fn(),
  dropCarriedPrompt: vi.fn(),
}))
vi.mock('@/features/agent/composer/attach/upload-draft-files', () => ({ uploadDraftFiles }))

import {
  draftLanding,
  draftOfPane,
  finishDraftThread,
  showSentThread,
  takeBackSentThread,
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
  uploadDraftFiles.mockReset().mockImplementation(async (_ws, _chat, chosen: File[]) => {
    if (chosen.length === 0) return []
    calls.push('upload')
    return ['[a.txt](ref)']
  })
})

function watchLeave(): void {
  pickForDraft('c1', { model: 'sonnet' })
  const stop = useDraftPickStore.subscribe((picks) => {
    if (picks.c1) return
    calls.push('leave')
    stop()
  })
}

function sendFromPane(chatId: string): void {
  seedChatPaneRecord(windowPaneStore, held.paneId, held.draftId, null)
  showSentThread(held, chatId, { text: 'hello', presentation: 'chat' })
}

describe('finishDraftThread', () => {
  it('sends the first prompt as it is, leaving the level to the create', async () => {
    await finishDraftThread('c1', { ...prompt, permissionLevel: 'trusted' })
    expect(sendPrompt).toHaveBeenCalledWith('c1', 'c1', { ...prompt, acceptsDuring: [] })
  })

  it('moves the pane to the new chat even when the hand-over throws', async () => {
    sendFromPane('c1')
    sendPrompt.mockImplementation(() => {
      throw new Error('broken')
    })

    await expect(finishDraftThread('c1', prompt)).rejects.toThrow('broken')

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
    await finishDraftThread('c1', { ...prompt, placement: 'pip' })
    expect(sendPrompt).toHaveBeenCalledWith('c1', 'c1', { ...prompt, acceptsDuring: [] })
  })

  it('uploads to the new chat, sends the links with the prompt, then leaves the draft', async () => {
    watchLeave()
    holdDraftFiles(held.draftId, files)

    writeDraft('c1', 'and more')
    await finishDraftThread('c1', { ...prompt, files })

    expect(uploadDraftFiles).toHaveBeenCalledWith('c1', 'c1', files)
    expect(sendPrompt).toHaveBeenCalledWith('c1', 'c1', {
      ...prompt,
      text: 'hello\n\n[a.txt](ref)',
      acceptsDuring: [],
    })
    expect(calls).toEqual(['upload', 'send', 'leave'])
    expect(readDraft('c1')).toBe('and more')
    expect(useDraftFilesStore.getState().c1).toBeUndefined()
    expect(useDraftPickStore.getState().c1).toBeUndefined()
  })

  it('keeps the words in storage while the upload is open, and clears them once accepted', async () => {
    let uploaded = () => {}
    uploadDraftFiles.mockImplementation(
      () => new Promise<string[]>((resolve) => (uploaded = () => resolve(['[a.txt](ref)']))),
    )

    const finished = finishDraftThread('c1', { ...prompt, files })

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
    pickForDraft('c1', { model: 'sonnet' })
    const lockedAtLeave: unknown[] = []
    const stop = useDraftPickStore.subscribe((picks) => {
      if (picks.c1) return
      lockedAtLeave.push(useDraftSendingStore.getState().c1)
      stop()
    })

    const finished = finishDraftThread('c1', { ...prompt, files })

    expect(useDraftSendingStore.getState().c1).toBe(true)
    release()
    await finished
    expect(lockedAtLeave).toEqual([false])
  })

  it('keeps text already in the new chat’s draft, behind the prompt until it is sent', async () => {
    const release = holdUpload()
    writeDraft('c1', 'typed first')

    const finished = finishDraftThread('c1', { ...prompt, files })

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
    act(() => void (finished = finishDraftThread('c1', { ...prompt, text, files })))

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
      first: prompt,
      kept: 'hello\n\nand more',
      toast: { title: 'Could not attach that file' },
    },
    {
      behaviour: 'keeps a prompt the links made too large to send',
      arrange: tooLarge,
      first: prompt,
      kept: 'hello\n\n[a.txt](ref)\n\nand more',
      toast: { description: 'This prompt is too large to submit.' },
    },
    {
      behaviour: 'puts the links in the terminal chat’s draft',
      arrange: () => {},
      first: terminal,
      kept: 'and more\n\n[a.txt](ref)',
      toast: null,
    },
  ])('$behaviour', async ({ arrange, first, kept, toast }) => {
    arrange()
    const added = vi.spyOn(toastManager, 'add')

    writeDraft('c1', 'and more')
    await finishDraftThread('c1', { ...first, files })

    expect(readDraft('c1')).toBe(kept)
    expect(added.mock.calls.map(([shown]) => shown)).toEqual(
      toast ? [expect.objectContaining(toast)] : [],
    )
  })

  it('sends nothing when an upload fails or the chat opens on its terminal', async () => {
    uploadFails()
    watchLeave()
    await finishDraftThread('c1', { ...prompt, files })
    await finishDraftThread('c2', { ...terminal, files })

    expect(sendPrompt).not.toHaveBeenCalled()
    expect(calls).toEqual(['leave'])
  })

  it('opens on the terminal without sending when the draft chose it', async () => {
    const terminal = { ...prompt, presentation: 'terminal' as const }
    await finishDraftThread('c1', terminal)
    expect(sendPrompt).not.toHaveBeenCalled()
    expect(draftLanding(terminal).presentation).toBe('terminal')
    expect(draftLanding(prompt).presentation).toBe('chat')
  })
})

describe('the draft a thread was started from', () => {
  it('gives its text to the new chat at once, so the next one there starts blank', () => {
    writeDraft(held.draftId, 'typed')
    seedChatPaneRecord(windowPaneStore, held.paneId, held.draftId, null)
    showSentThread(held, 'c1', { text: '', presentation: 'terminal' })
    expect(readDraft('c1')).toBe('typed')
    expect(readDraft(held.draftId)).toBe('')
  })
})

describe('a second thread begun at the same place while the first is still uploading', () => {
  it('keeps its own text, and the first thread gets only its own', async () => {
    let release = () => {}
    uploadDraftFiles.mockImplementation(
      () => new Promise<string[]>((resolve) => (release = () => resolve([]))),
    )
    seedChatPaneRecord(windowPaneStore, held.paneId, held.draftId, null)
    showSentThread(held, 'c1', { text: 'hello', presentation: 'chat' })
    const finished = finishDraftThread('c1', { ...prompt, files })
    writeDraft(held.draftId, 'the second thread')
    release()
    await finished
    expect(readDraft(held.draftId)).toBe('the second thread')
    expect(readDraft('c1')).toBe('')
  })
})

describe('what a sent draft was holding', () => {
  const send = () => {
    seedChatPaneRecord(windowPaneStore, held.paneId, held.draftId, null)
    holdDraftFiles(held.draftId, files)
    pickForDraft(held.draftId, { model: 'sonnet' })
    useDraftSendingStore.setState({ [held.draftId]: true })
    showSentThread(held, 'c1', { text: 'hello', presentation: 'chat' })
  }

  it('is free for the next thread of the place while the first still uploads', async () => {
    let release = () => {}
    uploadDraftFiles.mockImplementation(
      () => new Promise<string[]>((resolve) => (release = () => resolve([]))),
    )
    send()
    expect(useDraftFilesStore.getState()[held.draftId]).toBeUndefined()
    expect(useDraftPickStore.getState()[held.draftId]).toBeUndefined()
    expect(useDraftSendingStore.getState()[held.draftId]).toBe(false)
    const finished = finishDraftThread('c1', { ...prompt, files })
    holdDraftFiles(held.draftId, files)
    pickForDraft(held.draftId, { model: 'opus' })
    release()
    await finished
    expect(useDraftFilesStore.getState()[held.draftId]).toEqual(files)
    expect(useDraftPickStore.getState()[held.draftId]?.model).toBe('opus')
  })

  it('comes back to the draft when the thread cannot be created', () => {
    send()
    takeBackSentThread(held, 'c1')
    expect(useDraftFilesStore.getState()[held.draftId]).toEqual(files)
    expect(useDraftPickStore.getState()[held.draftId]?.model).toBe('sonnet')
  })

  it('brings terminal text back to the draft when the thread cannot be created', () => {
    seedChatPaneRecord(windowPaneStore, held.paneId, held.draftId, null)
    writeDraft(held.draftId, 'typed')
    showSentThread(held, 'c1', { text: '', presentation: 'terminal' })
    takeBackSentThread(held, 'c1')
    expect(readDraft(held.draftId)).toBe('typed')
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
    await finishDraftThread('c1', { ...prompt, text: '' })
    expect(sendPrompt).not.toHaveBeenCalled()
  })
})
