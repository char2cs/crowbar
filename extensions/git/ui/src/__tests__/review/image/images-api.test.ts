import { request } from '@crowbar/pane-sdk'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { ChangedImages } from '@/review/image/changed-images'
import { getImages } from '@/review/image/images-api'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn() }))

const requestMock = vi.mocked(request)

interface Chunk {
  data: string | null
  next: number
  too_large: boolean
}

function chunk(data: string | null, next = 0): Chunk {
  return { data, next, too_large: false }
}

const TOO_LARGE = { data: null, next: 0, too_large: true }

type Chunks = Record<string, Chunk>

function serve(chunks: Chunks) {
  requestMock.mockImplementation(async (_action, args) => {
    const { side, offset } = args as { side: string; offset: number }
    return chunks[`${side} ${offset}`]
  })
}

beforeEach(() => {
  requestMock.mockReset()
})

describe('getImages', () => {
  it.each<{ name: string; chunks: Chunks; images: ChangedImages }>([
    {
      name: 'both sides, chunk by chunk',
      chunks: { 'old 0': chunk('ab', 2), 'old 2': chunk('cd'), 'new 0': chunk('ef') },
      images: { old: 'abcd', new: 'ef', tooLarge: false },
    },
    {
      name: 'a side that does not exist',
      chunks: { 'old 0': chunk(null), 'new 0': chunk('ef') },
      images: { old: null, new: 'ef', tooLarge: false },
    },
    {
      name: 'a side that is too large',
      chunks: { 'old 0': chunk('ab'), 'new 0': TOO_LARGE },
      images: { old: 'ab', new: null, tooLarge: true },
    },
    {
      name: 'a side that is gone while it is read',
      chunks: { 'old 0': chunk('ab', 2), 'old 2': chunk(null), 'new 0': chunk('ef') },
      images: { old: null, new: 'ef', tooLarge: false },
    },
  ])('reads $name', async ({ chunks, images }) => {
    serve(chunks)
    expect(await getImages({ wsId: 'w' }, { path: 'a.png' })).toEqual(images)
  })
})
