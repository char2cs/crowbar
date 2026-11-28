import { beforeEach, describe, expect, it } from 'vitest'
import {
  loadDraft,
  openDraftBox,
  readDraft,
  saveDraft,
  writeDraft,
} from '@/features/agent/composer/lib/draft-persistence'

function box(text: string) {
  const held = { text }
  return { held, read: () => held.text, write: (next: string) => void (held.text = next) }
}

beforeEach(() => localStorage.clear())

describe('a draft', () => {
  it('is read from and written to storage while no box shows it', () => {
    writeDraft('c1', 'kept')

    expect(readDraft('c1')).toBe('kept')
    expect(loadDraft('c1')).toBe('kept')
  })

  it('belongs to the box showing it, and to the newer one when two overlap', () => {
    saveDraft('c1', 'stored')
    const older = box('older')
    const newer = box('')
    const closeOlder = openDraftBox('c1', older)
    const closeNewer = openDraftBox('c1', newer)
    closeOlder()

    expect(readDraft('c1')).toBe('')
    writeDraft('c1', 'typed')
    expect(newer.held.text).toBe('typed')
    expect(loadDraft('c1')).toBe('stored')

    closeNewer()
    expect(readDraft('c1')).toBe('stored')
  })
})
