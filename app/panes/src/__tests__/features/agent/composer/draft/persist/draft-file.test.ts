import { act, renderHook, waitFor } from '@testing-library/react'
import { IDBFactory } from 'fake-indexeddb'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import {
  changeDraftFiles,
  forgetDraftFiles,
  forgetDraftFilesUnless,
  moveDraftFiles,
  openDraftFiles,
  storedDraftFiles,
  useDraftFiles,
} from '@/features/agent/composer/draft/persist/draft-file'
import { getDB } from '@/lib/persistence/idb/idb'
import { toastManager } from '@/lib/interaction/toast-manager'

const PICTURE = { path: '/tmp/shot.png', name: 'shot.png', size: 3 }
const notes = () => new File(['some words'], 'a.txt', { type: 'text/plain', lastModified: 7 })
const heldBy = (draftId: string) => renderHook(() => useDraftFiles(draftId)).result

beforeEach(() => vi.stubGlobal('indexedDB', new IDBFactory()))

afterEach(async () => {
  await forgetDraftFiles('d1')
  leaveShell()
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

async function reopened(draftId: string) {
  vi.resetModules()
  const page = await import('@/features/agent/composer/draft/persist/draft-file')
  const { result } = renderHook(() => page.useDraftFiles(draftId))
  await act(() => page.openDraftFiles(draftId))
  return result.current
}

describe('the files of a draft', () => {
  it('are there again in another page, with what is in them', async () => {
    await changeDraftFiles('d1', () => [PICTURE, notes()])

    const [picture, file] = (await reopened('d1')) ?? []

    expect(picture).toEqual(PICTURE)
    expect(file).toMatchObject({ name: 'a.txt', type: 'text/plain', lastModified: 7 })
    await expect((file as File).text()).resolves.toBe('some words')
    await expect(reopened('d2')).resolves.toBeUndefined()
  })

  it('keeps every file when two are attached at once', async () => {
    const held = heldBy('d1')
    void changeDraftFiles('d1', (files) => [...files, PICTURE])
    void changeDraftFiles('d1', (files) => [...files, notes()])
    await waitFor(() =>
      expect(held.current?.map(({ name }) => name)).toEqual(['shot.png', 'a.txt']),
    )
  })

  it.each([
    ['here', async () => heldBy('d1').current],
    ['in another page', () => reopened('d1')],
  ])('are gone %s once they are forgotten', async (_name, read) => {
    await changeDraftFiles('d1', () => [PICTURE])
    await forgetDraftFiles('d1')
    await openDraftFiles('d1')
    await expect(read()).resolves.toBeUndefined()
  })

  it('says so when a file cannot be kept, and shows none', async () => {
    vi.spyOn(console, 'error').mockImplementation(() => {})
    const said = vi.spyOn(toastManager, 'add')
    vi.stubGlobal('indexedDB', undefined)
    await changeDraftFiles('d1', () => [PICTURE])
    expect(said).toHaveBeenCalledWith(
      expect.objectContaining({ title: 'Could not attach that file' }),
    )
    expect(heldBy('d1').current).toBeUndefined()
  })

  it('move to the thread that was started from the draft', async () => {
    await changeDraftFiles('d1', () => [notes()])
    await moveDraftFiles('d1', 't1')
    await moveDraftFiles('d1', 't2')

    expect(heldBy('d1').current).toBeUndefined()
    expect(heldBy('t1').current).toEqual([notes()])
    await expect(reopened('d1')).resolves.toBeUndefined()
    await expect(storedDraftFiles('t1')).resolves.toEqual([notes()])
    await expect(storedDraftFiles('t2')).resolves.toBeUndefined()
  })

  it('go when nothing they were attached to is there, unless they are being sent', async () => {
    const all = ['alive', 'gone', 'sending']
    for (const id of all) await changeDraftFiles(id, () => [notes()])
    await navigator.locks.request('crowbar:draft-files:sending', () =>
      forgetDraftFilesUnless((id) => id === 'alive'),
    )
    const left = await Promise.all(all.map(storedDraftFiles))
    expect(left.map((files) => files?.length)).toEqual([1, undefined, 1])
  })
})

describe('the files a phone picked for a draft', () => {
  const bringing = (answer: () => Promise<Response>) => vi.stubGlobal('fetch', vi.fn(answer))

  beforeEach(() => {
    setDevice('phone')
    enterShell()
  })

  it('are kept with what is in them, as the picked copy does not last', async () => {
    bringing(async () => ({ ok: true, blob: async () => new Blob(['pixels']) }) as Response)
    await changeDraftFiles('d1', () => [PICTURE])
    bringing(async () => new Response(null, { status: 404 }))

    const [picture] = (await reopened('d1')) ?? []

    expect(picture?.name).toBe('shot.png')
    await expect((picture as File).text()).resolves.toBe('pixels')
  })

  it.each([
    ['attached', () => changeDraftFiles('d1', () => [PICTURE, notes()])],
    [
      'opened again',
      async () => {
        await (await getDB()).put('draft-files', [PICTURE], 'd1')
        await openDraftFiles('d1')
        await changeDraftFiles('d1', (held) => [...held, notes()])
      },
    ],
  ])('are left out, and named, when they are gone as the draft is %s', async (_when, attach) => {
    bringing(async () => new Response(null, { status: 404 }))
    const said = vi.spyOn(toastManager, 'add')

    await attach()

    expect(heldBy('d1').current?.map(({ name }) => name)).toEqual(['a.txt'])
    expect(said.mock.calls.map(([shown]) => shown?.description)).toEqual([
      'shot.png can no longer be read. Attach it again.',
    ])
    await expect(storedDraftFiles('d1')).resolves.toHaveLength(1)
  })
})
