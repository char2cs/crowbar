import { describe, expect, test } from 'bun:test'
import {
  isMeasuredBy,
  lostIn,
  measuredIn,
  tellTrails,
  trailsIn,
  worstOf,
  wrongIn,
} from './trail.mjs'

const SIDES = { width: 120, rows: 6 }
const WORD = { from: 30, to: 60 }
const MOST = 1
const isInk = (x, row) => (x * 7 + row * 5) % 11 < 4

function picture(shift, { covered = SIDES.width } = {}) {
  const pixels = new Uint8Array(SIDES.width * SIDES.rows).fill(240)
  for (let at = 0; at < pixels.length; at += 1) {
    const [x, row] = [at % SIDES.width, Math.floor(at / SIDES.width)]
    const inWord = shift !== null && x - shift >= WORD.from && x - shift < WORD.to
    if (inWord && x < covered && isInk(x - shift, row)) pixels[at] = 20
  }
  return pixels
}

const film = (...pictures) => Buffer.concat(pictures)
const seen = (ours, webs) =>
  trailsIn([film(...ours), film(...webs)], { ...SIDES, scale: 3, spans: [WORD, WORD] })

describe('how far a web page trails behind ours', () => {
  const still = picture(0)

  test.each([
    ['both move as one', [picture(30), picture(30)], 0],
    ['the web page trails', [picture(30), picture(21)], 3],
    ['the web page is ahead', [picture(12), picture(18)], 2],
    [
      'both lie under a page that came over them',
      [picture(-9, { covered: 90 }), picture(-9, { covered: 90 })],
      0,
    ],
    ['the web page is gone where ours is', [picture(30), picture(null)], null],
    ['our title is gone where the web page is', [picture(null), picture(30)], null],
  ])('%s', (_, [ours, web], apart) => {
    expect(seen([still, ours], [still, web]).map((trail) => trail.apart)).toEqual([0, apart])
  })

  test('a page that left the screen is no frame', () => {
    expect(seen([still, picture(100)], [still, picture(100)])).toHaveLength(1)
  })

  test('a film without the words says so', () => {
    expect(() => seen([picture(null)], [still])).toThrow('nothing is drawn between 30 and 60')
  })

  test('a slide counts its frames at the beginning, in the middle and at the end', () => {
    const ways = [3, 30, 33, 45, 60, 69, null, 100]
    const pictures = [still, ...ways.map((way) => picture(way))]
    expect(measuredIn(seen(pictures, pictures))).toEqual([1, 3, 2])
    const gone = [still, ...ways.map((way) => picture(way > 24 && way < 50 ? null : way))]
    expect(measuredIn(seen(pictures, gone))).toEqual([1, 0, 2])
  })

  test.each([
    ['all the way', [3, 9, 30, 33, 60, 69], [true, true]],
    ['half the way', [3, 9, 30, 33], [false, true]],
    ['hardly at all', [3, 9], [false, false]],
  ])('a slide that goes %s is measured where it has to go', (_, ways, isEnough) => {
    const pictures = [still, ...ways.map((way) => picture(way))]
    const trails = seen(pictures, pictures)
    const least = [
      [2, 2, 2],
      [2, 2, 0],
    ]
    expect(least.map((counts) => isMeasuredBy(trails, counts))).toEqual(isEnough)
  })

  test('a page that goes under another counts by the way it can be seen', () => {
    const covered = (way) => picture(way, { covered: 120 + Math.ceil(way / 0.3) })
    const pictures = [still, ...[-2, -12, -15, -25].map(covered)]
    expect(measuredIn(seen(pictures, pictures))).toEqual([1, 2, 1])
  })

  test('what is apart and what is not measured are told one by one', () => {
    const trails = seen([still, picture(30), picture(30)], [still, picture(21), picture(null)])
    expect(wrongIn(trails, MOST).map((trail) => trail.frame)).toEqual([1])
    expect(lostIn(trails).map((trail) => trail.frame)).toEqual([2])
    expect(tellTrails(trails, MOST)).toBe(
      [
        'of 3 frames 1 are apart and 1 are not measured',
        'measured at the beginning, in the middle and at the end: 0, 1, 0',
        '  frame 1: our title moved 10.0, the web page’s words 7.0',
        '  frame 2: our title moved 10.0, the web page’s words not measured',
      ].join('\n'),
    )
  })

  test('the frame that is farthest apart is the worst', () => {
    const trails = seen([still, picture(30), picture(30)], [still, picture(21), picture(12)])
    expect(worstOf(wrongIn(trails, MOST)).frame).toBe(2)
  })
})
