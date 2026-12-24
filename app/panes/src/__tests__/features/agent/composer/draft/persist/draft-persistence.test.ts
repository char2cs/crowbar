import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  holdDraftPicture,
  openDraftBox,
  readDraft,
  settleDraftPicture,
  writeDraft,
} from '@/features/agent/composer/draft/persist/draft-persistence'

function box(text: string, settlePicture = vi.fn()) {
  const held = { text }
  return {
    held,
    settlePicture,
    read: () => held.text,
    write: (next: string) => void (held.text = next),
  }
}

beforeEach(() => localStorage.clear())

describe('a draft', () => {
  it('is read from and written to storage while no box shows it', () => {
    writeDraft('c1', 'kept')

    expect(readDraft('c1')).toBe('kept')
  })

  it('belongs to the box showing it, and to the newer one when two overlap', () => {
    writeDraft('c1', 'stored')
    const older = box('older')
    const newer = box('')
    const closeOlder = openDraftBox('c1', older)
    const closeNewer = openDraftBox('c1', newer)
    closeOlder()

    expect(readDraft('c1')).toBe('')
    writeDraft('c1', 'typed')
    expect(newer.held.text).toBe('typed')

    closeNewer()
    expect(readDraft('c1')).toBe('stored')
  })
})

const SHOT = '![shot.png](chats/c1/attachments/shot.png)'

function leftOutOnceItsPageIsGone() {
  writeDraft('c1', 'look\n\n![shot.png](blob:http://old-page/1)\n\nafter')

  expect(readDraft('c1')).not.toContain('blob:')
  expect(readDraft('c1')).toContain('look')
  expect(readDraft('c1')).toContain('after')
}

function staysWhileItsUploadRunsAndTakesItsAddress() {
  holdDraftPicture('blob:here/2')
  writeDraft('c1', '![shot.png](blob:here/2)')
  expect(readDraft('c1')).toContain('blob:here/2')

  settleDraftPicture('c1', 'blob:here/2', SHOT)

  expect(readDraft('c1')).toBe(SHOT)
}

function isSettledByTheBoxShowingTheDraft() {
  const shown = box('')
  const close = openDraftBox('c1', shown)

  settleDraftPicture('c1', 'blob:here/3', null)
  close()

  expect(shown.settlePicture).toHaveBeenCalledWith('blob:here/3', null)
}

describe('a picture in a draft', () => {
  it.each([
    ['is left out once the page that was uploading it is gone', leftOutOnceItsPageIsGone],
    [
      'stays while its upload is running and takes the uploaded address after it',
      staysWhileItsUploadRunsAndTakesItsAddress,
    ],
    ['is settled by the box showing the draft when there is one', isSettledByTheBoxShowingTheDraft],
  ])('%s', (_, holds) => {
    expect.hasAssertions()
    holds()
  })
})
