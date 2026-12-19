import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/api/upload-chunked.test.ts
import { uploadChatAttachment } from '@/features/agent/api/upload/upload-chat-attachment'
import { CHUNK_BYTES } from '@/features/agent/api/upload/upload-chunked'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
=======
import { uploadChatAttachment } from '@/features/agent/api/upload/upload-chat-attachment'
import { CHUNK_BYTES } from '@/features/agent/api/upload/upload-chunked'
import { recordWorkspaceScope } from '@/lib/workspace/scope/workspace-scope'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/api/upload/upload-chunked.test.ts

const BASE = '/v1/spaces/p1/threads/c1/attachments'

function envelope(data: unknown, status = 200) {
  return new Response(JSON.stringify({ success: true, data }), { status })
}

class FakeDaemon {
  readonly held = new Map<string, number>()
  readonly calls: string[] = []
  readonly handler = vi.fn(async (url: string, init: RequestInit) => this.respond(url, init))

  constructor(private readonly fail?: (offset: number) => boolean) {}

  private respond(url: string, init: RequestInit) {
    const [path, query] = url.slice(BASE.length).split('?')
    this.calls.push(`${init.method} ${path}${query ? `?${query}` : ''}`)
    if (path === '/uploads') return this.begin(init)
    const id = path.split('/')[2]
    if (init.method === 'DELETE') return this.discard(id)
    if (init.method === 'PUT') return this.receive(id, query, init)
    return envelope(
      { ref: `r/${id}`, fileName: `${id}-a.bin`, size: this.held.get(id), contentType: 't' },
      201,
    )
  }

  private begin(init: RequestInit) {
    const { id } = JSON.parse(init.body as string) as { id: string }
    return envelope({ received: this.held.get(id) ?? 0 })
  }

  private discard(id: string) {
    this.held.delete(id)
    return new Response(null, { status: 204 })
  }

  private receive(id: string, query: string, init: RequestInit) {
    const offset = Number(new URLSearchParams(query).get('offset'))
    if (this.fail?.(offset)) return Promise.reject(new TypeError('Network request failed'))
    this.held.set(id, offset + (init.body as Uint8Array).length)
    return envelope({ received: this.held.get(id) })
  }
}

const fakeDaemon = (fail?: (offset: number) => boolean) => new FakeDaemon(fail)

const chunkOffsets = (chunks: number) =>
  Array.from({ length: chunks + 1 }, (_, i) => i * CHUNK_BYTES)

const bigFile = (chunks: number, extra = 5) =>
  new File([new Uint8Array(chunks * CHUNK_BYTES + extra)], 'a.bin')

beforeEach(() => recordWorkspaceScope({ projectId: 'p1', repoId: 'r1', wsId: 'ws1' }))
afterEach(() => vi.unstubAllGlobals())

describe('uploadChatAttachment in chunks', () => {
  it.each([1, 2, 3])(
    'sends a file of %i chunks and a bit piece by piece, progress rising to the whole size',
    async (chunks) => {
      const daemon = fakeDaemon()
      vi.stubGlobal('fetch', daemon.handler)
      const file = bigFile(chunks)
      const seen: number[] = []
      const record = (loaded: number, total: number) => {
        expect(total).toBe(file.size)
        seen.push(loaded)
      }

      const result = await uploadChatAttachment({
        wsId: 'ws1',
        chatId: 'c1',
        input: { file },
        id: 'up1',
        onProgress: record,
      })

      expect(seen).toEqual([...chunkOffsets(chunks), file.size])
      expect(daemon.calls).toEqual([
        'POST /uploads',
        ...chunkOffsets(chunks).map((offset) => `PUT /uploads/up1?offset=${offset}`),
        'POST /uploads/up1/complete',
      ])
      expect(result).toEqual({
        ref: 'r/up1',
        filename: 'a.bin',
        size: file.size,
        contentType: 't',
      })
    },
  )

  it('sends a file of one chunk or less in a single request, as before', async () => {
    const daemon = fakeDaemon()
    vi.stubGlobal(
      'fetch',
      vi.fn(async () => envelope({ ref: 'r', fileName: 'f', size: 1, contentType: 't' }, 201)),
    )
    await uploadChatAttachment({
      wsId: 'ws1',
      chatId: 'c1',
      input: { file: new File([new Uint8Array(CHUNK_BYTES)], 'a') },
      id: 'x',
    })
    expect(fetch).toHaveBeenCalledTimes(1)
    expect(daemon.calls).toEqual([])
  })

  it('resumes from the bytes the daemon already holds when the same id is sent again', async () => {
    let dropAt: number | undefined = CHUNK_BYTES
    const daemon = fakeDaemon((offset) => offset === dropAt)
    vi.stubGlobal('fetch', daemon.handler)
    const file = bigFile(2)

    await expect(
      uploadChatAttachment({ wsId: 'ws1', chatId: 'c1', input: { file }, id: 'up1' }),
    ).rejects.toBeDefined()
    expect(daemon.held.get('up1')).toBe(CHUNK_BYTES)

    dropAt = undefined
    daemon.calls.length = 0
    const seen: number[] = []
    await uploadChatAttachment({
      wsId: 'ws1',
      chatId: 'c1',
      input: { file },
      id: 'up1',
      onProgress: (l) => seen.push(l),
    })

    expect(seen[0]).toBe(CHUNK_BYTES)
    expect(daemon.calls).not.toContain('PUT /uploads/up1?offset=0')
    expect(seen.at(-1)).toBe(file.size)
  })

  it('aborting stops sending and deletes what the daemon staged', async () => {
    const daemon = fakeDaemon()
    const controller = new AbortController()
    vi.stubGlobal(
      'fetch',
      vi.fn(async (url: string, init: RequestInit) => {
        if (init.signal?.aborted) throw new DOMException('Aborted', 'AbortError')
        return daemon.handler(url, init)
      }),
    )

    const upload = uploadChatAttachment({
      wsId: 'ws1',
      chatId: 'c1',
      input: { file: bigFile(3) },
      id: 'up1',
      signal: controller.signal,
      onProgress: (loaded) => loaded >= CHUNK_BYTES && controller.abort(),
    })

    await expect(upload).rejects.toBeDefined()
    expect(daemon.calls.at(-1)).toBe('DELETE /uploads/up1')
    expect(daemon.held.has('up1')).toBe(false)
    expect(daemon.calls.filter((c) => c.startsWith('PUT'))).toHaveLength(1)
  })
})
