import { afterEach, describe, expect, it } from 'vitest'
import { recalledThread, registerThreadRecall } from '@/lib/host/thread-recall'

const PLACE = { hostId: 'h1', spaceId: 's1' }

afterEach(() => {
  registerThreadRecall(() => null)
})

describe('recalledThread', () => {
  it.each([
    ['known', 'w1', PLACE],
    ['unknown', 'w2', null],
  ])('says where a %s thread is', (_name, id, place) => {
    registerThreadRecall((asked) => (asked === 'w1' ? PLACE : null))
    expect(recalledThread(id)).toEqual(place)
  })
})
