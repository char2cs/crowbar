import { describe, expect, it } from 'vitest'
import {
  holdDraftFiles,
  useDraftFilesStore,
} from '@/features/agent/composer/draft/persist/draft-file'

describe('holdDraftFiles', () => {
  it('keeps each draft’s files apart', () => {
    const notes = new File(['x'], 'a.txt')

    holdDraftFiles('d1', [notes])
    holdDraftFiles('d2', [])

    expect(useDraftFilesStore.getState().d1).toEqual([notes])
    expect(useDraftFilesStore.getState().d2).toEqual([])
  })
})
