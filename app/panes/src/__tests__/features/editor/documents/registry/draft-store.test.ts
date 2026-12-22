import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from 'vitest'
import { MONACO_LOAD_MS } from '@/__tests__/__fixtures__/editor/documents'
import { documentUri } from '@/features/editor/documents/registry/document-ref'
import { clearDraft, loadDrafts, putDrafts } from '@/features/editor/documents/registry/draft-store'
import { loadEditorHost, type EditorHost } from '@/features/editor/host/editor-host'
import { QUIET_PERIOD_MS } from '@/features/editor/lib/buffer/buffer-save'
import { workspaceRef } from '@/lib/api/document/documents'
import { toastManager } from '@/lib/interaction/toast-manager'
import { abortDuring, watchUnhandled } from '@/__tests__/__fixtures__/aborted-write'

const DOC = workspaceRef('ws-drafts', 'notes.md')
const URI = documentUri(DOC)

let host: EditorHost

beforeAll(async () => {
  host = await loadEditorHost()
}, MONACO_LOAD_MS)

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'Date'] })
  host.documents.open(DOC, 'markdown', 'disk')
})

afterEach(async () => {
  clearDraft(URI)
  host.documents.release(URI)
  vi.useRealTimers()
  await loadDrafts()
})

describe('draft store', () => {
  it('leaves no unhandled rejection when the database aborts a draft write', async () => {
    const watch = watchUnhandled()
    const put = abortDuring('put')
    try {
      await expect(
        putDrafts([{ uri: URI, text: 'typed', savedText: 'disk', updatedAt: 1 }]),
      ).rejects.toBeDefined()
      await watch.flush()
      expect(watch.seen).toEqual([])
    } finally {
      watch.stop()
      put.mockRestore()
    }
  })

  it('a dirty document is written once after the quiet period, not per keystroke', async () => {
    const puts = vi.spyOn(IDBObjectStore.prototype, 'put')
    for (let i = 1; i <= 30; i++) {
      host.documents.replace(URI, `typed ${i}`)
      vi.advanceTimersByTime(30)
    }

    expect(await loadDrafts()).toEqual(new Map())
    vi.advanceTimersByTime(QUIET_PERIOD_MS)

    const drafts = await loadDrafts()
    expect(drafts.get(URI)).toMatchObject({ uri: URI, text: 'typed 30', savedText: 'disk' })
    expect(puts).toHaveBeenCalledTimes(1)
    puts.mockRestore()
  })

  it.each([
    ['the quiet period passing', () => vi.advanceTimersByTime(QUIET_PERIOD_MS)],
    ['pagehide', () => window.dispatchEvent(new Event('pagehide'))],
  ])('a dirty document is flushed on %s', async (_trigger, fire) => {
    host.documents.replace(URI, 'typed before leaving')

    fire()

    expect((await loadDrafts()).get(URI)?.text).toBe('typed before leaving')
  })

  it('clearing a draft removes it', async () => {
    host.documents.replace(URI, 'typed')
    vi.advanceTimersByTime(QUIET_PERIOD_MS)
    expect((await loadDrafts()).has(URI)).toBe(true)

    clearDraft(URI)

    expect((await loadDrafts()).has(URI)).toBe(false)
  })

  it('a failed draft write reports why', async () => {
    const toastAdd = vi.spyOn(toastManager, 'add')
    const puts = vi.spyOn(IDBObjectStore.prototype, 'put').mockImplementation(() => {
      throw new DOMException('quota exceeded', 'QuotaExceededError')
    })
    host.documents.replace(URI, 'typed')
    vi.advanceTimersByTime(QUIET_PERIOD_MS)

    await vi.waitFor(() =>
      expect(toastAdd).toHaveBeenCalledWith(
        expect.objectContaining({ title: 'Keep the unsaved draft' }),
      ),
    )
    puts.mockRestore()
    toastAdd.mockRestore()
  })
})
