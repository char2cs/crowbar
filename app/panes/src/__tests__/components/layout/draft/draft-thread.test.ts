import { useDraftSendingStore } from '@/features/agent/lib/chat/draft-chat'
import { act, createElement, createRef } from 'react'
import { render, renderHook, waitFor } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { deferred } from '@/__tests__/__fixtures__/deferred'
import { seedChatPaneRecord } from '@/__tests__/__fixtures__/panes/view-state'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { readDraft, writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import {
  changeDraftFiles,
  forgetDraftFiles,
  storedDraftFiles,
  useDraftFiles,
} from '@/features/agent/composer/draft/persist/draft-file'
import { pickForDraft, useDraftPick } from '@/features/agent/composer/draft/persist/draft-pick'
import { ChatMarkdownEditor } from '@/features/agent/composer/plate/editor/chat-markdown-editor'
import type { ChatMarkdownEditorHandle } from '@/features/agent/composer/plate/editor/chat-markdown-editor-handle'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { ApiError } from '@/lib/errors/problem/api-error'
import { toastManager } from '@/lib/interaction/toast-manager'

const { sendPrompt, uploadDraftFiles } = vi.hoisted(() => ({
  sendPrompt: vi.fn(),
  uploadDraftFiles: vi.fn(),
}))
vi.mock('@/features/agent/stores/sending/prompt-sender', () => ({
  sendPrompt,
  recordCarriedPrompt: vi.fn(),
  dropCarriedPrompt: vi.fn(),
}))
vi.mock('@/features/agent/composer/attach/upload-draft-files', () => ({ uploadDraftFiles }))

import {
  acceptDraft,
  draftLanding,
  draftOfPane,
  finishDraftThread,
  finishUnsentFiles,
  showSentThread,
  takeBackSentThread,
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

beforeEach(async () => {
  calls = []
  localStorage.clear()
  resetWindowPaneStoreForTests()
  await forgetDraftFiles(held.draftId)
  await forgetDraftFiles('c1')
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

const holdingsOf = (draftId: string) => ({
  files: renderHook(() => useDraftFiles(draftId)).result.current,
  model: renderHook(() => useDraftPick(draftId)).result.current.model,
})

function sendFromPane(chatId: string): void {
  seedChatPaneRecord(windowPaneStore, held.paneId, held.draftId, null)
  showSentThread(held, chatId, { text: 'hello', presentation: 'chat' })
}

describe('finishDraftThread', () => {
  it('sends the first prompt as it is, leaving the level to the create', async () => {
    await finishDraftThread('c1', { ...prompt, permissionLevel: 'trusted' })
    expect(sendPrompt).toHaveBeenCalledWith('c1', 'c1', prompt)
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
    expect(sendPrompt).toHaveBeenCalledWith('c1', 'c1', prompt)
  })

  it('uploads to the new chat, sends the links with the prompt, and sends the rest later', async () => {
    writeDraft('c1', 'and more')
    await finishDraftThread('c1', { ...prompt, files })

    expect(uploadDraftFiles).toHaveBeenCalledWith('c1', 'c1', files)
    expect(sendPrompt).toHaveBeenCalledWith('c1', 'c1', {
      ...prompt,
      text: 'hello\n\n[a.txt](ref)',
    })
    expect(calls).toEqual(['upload', 'send'])
    expect(readDraft('c1')).toBe('and more')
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

  it('locks the new chat’s composer for the hand-over, and unlocks it after', async () => {
    const release = holdUpload()
    const finished = finishDraftThread('c1', { ...prompt, files })

    expect(useDraftSendingStore.getState().c1).toBe(true)
    release()
    await finished
    expect(useDraftSendingStore.getState().c1).toBe(false)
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
    await finishDraftThread('c1', { ...prompt, files })
    await finishDraftThread('c2', { ...terminal, files })

    expect(sendPrompt).not.toHaveBeenCalled()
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
  it('keeps its text while the thread is only being shown', () => {
    writeDraft(held.draftId, 'typed')
    seedChatPaneRecord(windowPaneStore, held.paneId, held.draftId, null)
    showSentThread(held, 'c1', { text: '', presentation: 'terminal' })
    expect(readDraft(held.draftId)).toBe('typed')
    expect(readDraft('c1')).toBe('')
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
  const HELD = { files, model: 'sonnet' }
  const send = async () => {
    seedChatPaneRecord(windowPaneStore, held.paneId, held.draftId, null)
    await changeDraftFiles(held.draftId, () => files)
    pickForDraft(held.draftId, { model: 'sonnet' })
    showSentThread(held, 'c1', { text: 'hello', presentation: 'chat' })
  }

  it('stays with the draft until the thread is there, which then has the files', async () => {
    await send()
    expect(holdingsOf(held.draftId)).toEqual(HELD)

    acceptDraft(held, 'c1', 'hello', 'chat')

    await waitFor(() => expect(holdingsOf(held.draftId)).toEqual({ files: undefined, model: '' }))
    await expect(storedDraftFiles('c1')).resolves.toEqual(files)
  })

  it('is still the draft’s when the thread cannot be created', async () => {
    await send()
    takeBackSentThread(held, 'c1')
    expect(holdingsOf(held.draftId)).toEqual(HELD)
  })

  it('brings terminal text back to the draft when the thread cannot be created', () => {
    seedChatPaneRecord(windowPaneStore, held.paneId, held.draftId, null)
    writeDraft(held.draftId, 'typed')
    showSentThread(held, 'c1', { text: '', presentation: 'terminal' })
    takeBackSentThread(held, 'c1')
    expect(readDraft(held.draftId)).toBe('typed')
  })
})

describe('the files of a thread that is there but has not got them yet', () => {
  const offline = new ApiError('away', 503, 'host_unreachable')
  const left = async () => {
    await changeDraftFiles('c1', () => files)
    writeDraft('c1', 'hello')
  }

  it('reach its message when the app ended while they were on their way', async () => {
    await left()

    await finishUnsentFiles('c1')
    await finishUnsentFiles('c1')

    expect(calls).toEqual(['upload'])
    expect(readDraft('c1')).toBe('hello\n\n[a.txt](ref)')
    expect(useDraftSendingStore.getState().c1).toBe(false)
    await expect(storedDraftFiles('c1')).resolves.toBeUndefined()
  })

  it('keep one that was attached while they were on their way', async () => {
    await left()
    const later = new File(['later'], 'b.txt')
    const uploading = deferred<string[]>()
    const started = deferred<void>()
    uploadDraftFiles.mockImplementation(() => {
      started.resolve()
      return uploading.promise
    })
    const finished = finishUnsentFiles('c1')
    await started.promise
    await changeDraftFiles('c1', (kept) => [...kept, later])
    uploading.resolve(['[a.txt](ref)'])
    await finished

    await expect(storedDraftFiles('c1')).resolves.toEqual([later])
  })

  it('are left to the page that is sending them', async () => {
    await left()
    const uploading = deferred<string[]>()
    uploadDraftFiles.mockReturnValue(uploading.promise)
    const sent = finishDraftThread('c1', { ...prompt, files })
    const reopened = finishUnsentFiles('c1')
    uploading.resolve(['[a.txt](ref)'])
    await Promise.all([sent, reopened])

    expect(uploadDraftFiles).toHaveBeenCalledOnce()
    await expect(storedDraftFiles('c1')).resolves.toBeUndefined()
  })

  it.each([
    { why: 'the host is away', error: offline, kept: files },
    {
      why: 'the host refuses them',
      error: new ApiError('no', 413, 'too_large'),
      kept: undefined,
    },
  ])('are kept only while they can still be sent: $why', async ({ error, kept }) => {
    await left()
    uploadDraftFiles.mockRejectedValue(error)
    await finishDraftThread('c1', { ...prompt, files })
    await expect(storedDraftFiles('c1')).resolves.toEqual(kept)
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
