import { act } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { deferred } from '@/__tests__/__fixtures__/deferred'
import { listed } from '@/__tests__/__fixtures__/listed'
import type { FilePage } from '@/listing/file-page'
import type { FilePosition } from '@/listing/file-position'
import { ListingFeed } from '@/listing/feed/listing-feed'
import type { Listing } from '@/listing/feed/listing'
import type { ListedFile } from '@/listing/listed-file'

function file(path: string, status: ListedFile['status'] = 'modified'): ListedFile {
  return listed(path, { status })
}

interface Asked {
  from: FilePosition | null
  answer(page: FilePage): Promise<void>
  fail(): Promise<void>
}

function pendingPage(from: FilePosition | null): Asked & { page: Promise<FilePage> } {
  const { promise, resolve, reject } = deferred<FilePage>()
  return {
    from,
    page: promise,
    answer: (page) => act(async () => resolve(page)),
    fail: () => act(async () => reject(new Error('git'))),
  }
}

function setup() {
  const asked: Asked[] = []
  const shown: Listing[] = []
  const read = (from: FilePosition | null) => {
    const pending = pendingPage(from)
    asked.push(pending)
    return pending.page
  }
  const feed = new ListingFeed(read, (listing) => shown.push(listing))
  const paths = () => shown.at(-1)?.files.map((entry) => entry.path)
  feed.refresh()
  return { feed, asked, shown, paths }
}

function next(path: string): FilePosition {
  return { path, untracked: false }
}

describe('ListingFeed', () => {
  it('shows the first page at once and adds the following ones', async () => {
    const { asked, shown, paths } = setup()
    await asked[0].answer({ files: [file('a')], next: next('b') })
    expect(shown.at(-1)).toMatchObject({ loaded: true, complete: false })
    expect(paths()).toEqual(['a'])

    await asked[1].answer({ files: [file('b')], next: null })

    expect(asked.map((entry) => entry.from)).toEqual([null, next('b')])
    expect(shown.at(-1)).toMatchObject({ loaded: true, complete: true, failed: false })
    expect(paths()).toEqual(['a', 'b'])
  })

  it('keeps the old list until the new one is complete', async () => {
    const { feed, asked, paths } = setup()
    await asked[0].answer({ files: [file('a'), file('b')], next: null })
    feed.refresh()
    await asked[1].answer({ files: [file('c')], next: next('d') })
    expect(paths()).toEqual(['a', 'b'])

    await asked[2].answer({ files: [file('d')], next: null })

    expect(paths()).toEqual(['c', 'd'])
  })

  it('reads one list at a time, and once more after changes in the meantime', async () => {
    const { feed, asked, paths } = setup()
    feed.refresh()
    feed.refresh()
    expect(asked).toHaveLength(1)

    await asked[0].answer({ files: [file('a')], next: null })
    expect(asked).toHaveLength(2)
    await asked[1].answer({ files: [file('b')], next: null })

    expect(asked).toHaveLength(2)
    expect(paths()).toEqual(['b'])
  })

  it('keeps what it has when a page cannot be read, and a refresh recovers', async () => {
    const { feed, asked, shown, paths } = setup()
    await asked[0].answer({ files: [file('a')], next: next('b') })
    await asked[1].fail()
    expect(shown.at(-1)).toMatchObject({ loaded: true, complete: false, failed: true })
    expect(paths()).toEqual(['a'])

    feed.refresh()
    expect(shown.at(-1)).toMatchObject({ failed: false })
    await asked[2].answer({ files: [], next: next('a') })
    expect(paths()).toEqual(['a'])
    await asked[3].answer({ files: [file('c')], next: null })

    expect(shown.at(-1)).toMatchObject({ complete: true, failed: false })
    expect(paths()).toEqual(['c'])
  })

  it.each([
    {
      name: 'a file once that left the index and is still on disk',
      files: [file('a', 'deleted'), file('a', 'untracked'), file('b', 'untracked')],
      shows: ['a deleted', 'b untracked'],
    },
    { name: 'nothing when nothing changed', files: [], shows: [] },
  ])('lists $name', async ({ files, shows }) => {
    const { asked, shown } = setup()
    await asked[0].answer({ files, next: null })

    const lines = shown.at(-1)?.files.map(({ path, status }) => `${path} ${status}`)
    expect(lines).toEqual(shows)
    expect(shown.at(-1)).toMatchObject({ loaded: true, complete: true })
  })

  it('says nothing any more once it is stopped', async () => {
    const { feed, asked, shown } = setup()
    feed.stop()

    await asked[0].answer({ files: [file('a')], next: next('b') })

    expect(asked).toHaveLength(1)
    expect(shown.filter((listing) => listing.loaded)).toEqual([])
  })
})
