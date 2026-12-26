import { knowThread } from '@/__tests__/__fixtures__/workspace/known-threads'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import {
  projectDTO,
  resetEntities,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { describe, it, expect, vi, beforeEach, onTestFinished } from 'vitest'

vi.mock('@/lib/api/fetch', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/fetch')>()),
  apiFetch: vi.fn(),
}))

import { ApiError } from '@/lib/errors/problem/api-error'
import { toastManager } from '@/lib/interaction/toast-manager'
import { apiFetch } from '@/lib/api/fetch'
import {
  HOST_DOCUMENT_TRANSPORT_CODE,
  PREVIEW_ABSENT,
  readDocument,
  readDocumentFromDisk,
  workspaceRef,
  writeDocument,
  type DocumentRef,
} from '@/lib/api/document/documents'

const fetchMock = apiFetch as ReturnType<typeof vi.fn>
const WS_REF: DocumentRef = { authority: 'workspace', workspaceId: 'w1', path: 'src/a.ts' }

const toastAdd = vi.spyOn(toastManager, 'add')

beforeEach(() => {
  fetchMock.mockReset()
  toastAdd.mockClear()
})

describe('readDocument', () => {
  it.each([
    [
      'reads a workspace document by workspace and relative path',
      WS_REF,
      { ...WS_REF, content: 'export {}\n' },
      '/v1/documents/content?workspace=w1&path=src%2Fa.ts',
      { ref: WS_REF, text: 'export {}\n' },
    ],
    [
      'reads an absolute path and returns the document the daemon resolved',
      { absolutePath: '/tmp/x.md' },
      { authority: 'host', path: '/private/tmp/x.md', content: '# x' },
      '/v1/documents/content?path=%2Ftmp%2Fx.md',
      { ref: { authority: 'host', path: '/private/tmp/x.md' }, text: '# x' },
    ],
  ])('%s', async (_name, ref, response, url, expected) => {
    fetchMock.mockResolvedValue(response)

    const read = await readDocument(ref)

    expect(fetchMock).toHaveBeenCalledWith(url)
    expect(read).toEqual(expected)
  })

  it('decodes a base64 payload byte-faithfully', async () => {
    fetchMock.mockResolvedValue({ ...WS_REF, content: btoa('\x00\xff\xe9'), encoding: 'base64' })

    const read = await readDocument(WS_REF)

    expect(read.text).toBe('\x00\xff\xe9')
  })

  it('rejects a host read off the local socket with the transport code', async () => {
    fetchMock.mockRejectedValue(new ApiError('refused', 403, HOST_DOCUMENT_TRANSPORT_CODE))

    await expect(readDocument({ absolutePath: '/etc/hosts' })).rejects.toMatchObject({
      status: 403,
      problem: { code: 'host_document_requires_local_transport' },
    })
  })
})

describe('readDocumentFromDisk', () => {
  it('answers the text, or null when the file is gone', async () => {
    fetchMock
      .mockResolvedValueOnce({ ...WS_REF, content: 'x' })
      .mockRejectedValueOnce(new ApiError('no such file', 404))

    expect(await readDocumentFromDisk(workspaceRef('w1', 'src/a.ts'))).toBe('x')
    expect(await readDocumentFromDisk(workspaceRef('w1', 'src/a.ts'))).toBeNull()
    expect(toastAdd).not.toHaveBeenCalled()
  })

  it('a failed disk read is logged, never toasted', async () => {
    const logged = vi.spyOn(console, 'error').mockImplementation(() => {})
    onTestFinished(() => logged.mockRestore())
    const failure = new ApiError('permission denied', 403)
    fetchMock.mockRejectedValueOnce(failure)

    expect(await readDocumentFromDisk(workspaceRef('w1', 'src/a.ts'))).toBeNull()
    expect(logged).toHaveBeenCalledWith('Read the file from disk:', failure)
    expect(toastAdd).not.toHaveBeenCalled()
  })
})

describe('readDocumentFromDisk for a peek', () => {
  it('a file the peek may not read is absent, with no toast', async () => {
    fetchMock
      .mockRejectedValueOnce(new ApiError('remote transport', 409, HOST_DOCUMENT_TRANSPORT_CODE))
      .mockRejectedValueOnce(new ApiError('outside the workspace', 403))
      .mockRejectedValueOnce(new ApiError('daemon unreachable', 503))

    const sdkFile = { absolutePath: '/usr/lib/go/src/fmt/print.go' }
    expect(await readDocumentFromDisk(sdkFile, PREVIEW_ABSENT)).toBeNull()
    expect(await readDocumentFromDisk(sdkFile, PREVIEW_ABSENT)).toBeNull()
    expect(toastAdd).not.toHaveBeenCalled()

    const logged = vi.spyOn(console, 'error').mockImplementation(() => {})
    onTestFinished(() => logged.mockRestore())
    expect(await readDocumentFromDisk(sdkFile, PREVIEW_ABSENT)).toBeNull()
    expect(logged).toHaveBeenCalledTimes(1)
    expect(toastAdd).not.toHaveBeenCalled()
  })
})

describe('a file of a Space root, which no thread owns', () => {
  const ref: DocumentRef = { authority: 'workspace', workspaceId: 's1', path: 'src/a.ts' }

  beforeEach(() => {
    resetEntities()
    seedProjects([projectDTO({ id: 's1', root: '/h/s1' })])
  })

  it('is read by its Space and relative path, and stays the document asked for', async () => {
    fetchMock.mockResolvedValue({ authority: 'host', path: '/h/s1/src/a.ts', content: 'x' })

    const read = await readDocument(ref)

    expect(fetchMock).toHaveBeenCalledWith('/v1/documents/content?space=s1&path=src%2Fa.ts')
    expect(read).toEqual({ ref, text: 'x' })
  })

  it.each([
    ['a Space', 's1'],
    ['a thread', 't1'],
  ])('of %s goes to its host, never to this machine', async (_name, workspaceId) => {
    resetHostWorld()
    pairRemoteHost('host-1')
    seedProjects([projectDTO({ id: 's1', root: '/h/s1', hostId: 'host-1' })])
    knowThread({ projectId: 's1', wsId: 't1' })
    fetchMock.mockResolvedValue({ authority: 'host', path: '/h/s1/src/a.ts', content: 'x' })

    await readDocument({ ...ref, workspaceId })
    await writeDocument({ ...ref, workspaceId }, 'x')

    const remote = 'crowbar://host-1/v1/documents/content'
    expect(fetchMock.mock.calls.map(([url]) => String(url).split('?')[0])).toEqual([remote, remote])
    resetHostWorld()
  })

  it('is written by its Space and relative path', async () => {
    fetchMock.mockResolvedValue({ authority: 'host', path: '/h/s1/src/a.ts' })

    const written = await writeDocument(ref, 'x')

    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(JSON.parse(init.body as string)).toEqual({ space: 's1', path: 'src/a.ts', content: 'x' })
    expect(written).toEqual(ref)
  })
})

describe('writeDocument', () => {
  it('writes base64 bytes when asked', async () => {
    const ref: DocumentRef = { authority: 'workspace', workspaceId: 'w1', path: 'a.bin' }
    fetchMock.mockResolvedValue(ref)

    const written = await writeDocument(ref, 'AA==', { encoding: 'base64' })

    const [url, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(url).toBe('/v1/documents/content')
    expect(init.method).toBe('PUT')
    expect(JSON.parse(init.body as string)).toEqual({
      workspaceId: 'w1',
      path: 'a.bin',
      content: 'AA==',
      encoding: 'base64',
    })
    expect(written).toEqual(ref)
  })

  it('writes a host document by its absolute path alone', async () => {
    const ref: DocumentRef = { authority: 'host', path: '/tmp/x.md' }
    fetchMock.mockResolvedValue(ref)

    await writeDocument(ref, 'text')

    const [, init] = fetchMock.mock.calls[0] as [string, RequestInit]
    expect(JSON.parse(init.body as string)).toEqual({ path: '/tmp/x.md', content: 'text' })
  })
})
