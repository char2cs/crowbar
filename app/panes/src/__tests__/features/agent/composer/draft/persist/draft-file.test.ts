import { act, renderHook, waitFor } from '@testing-library/react'
import { IDBFactory } from 'fake-indexeddb'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import {
  changeDraftFiles,
  forgetDraftFiles,
  openDraftFiles,
  useDraftFiles,
} from '@/features/agent/composer/draft/persist/draft-file'
import { toastManager } from '@/lib/interaction/toast-manager'

const PICTURE = { path: '/tmp/shot.png', name: 'shot.png', size: 3 }
const notes = () => new File(['some words'], 'a.txt', { type: 'text/plain', lastModified: 7 })
const heldBy = (draftId: string) => renderHook(() => useDraftFiles(draftId)).result

beforeEach(() => vi.stubGlobal('indexedDB', new IDBFactory()))

afterEach(async () => {
  await forgetDraftFiles('d1')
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
})
