import { describe, expect, test } from 'bun:test'
import { movingIn, tellTrails, trailsIn, worstOf, wrongIn } from './trail.mjs'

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

  test('what is wrong is told frame by frame, and not measured is not apart', () => {
    const trails = seen([still, picture(30), picture(30)], [still, picture(21), picture(null)])
    expect(wrongIn(trails, MOST).map((trail) => trail.frame)).toEqual([1, 2])
    expect(movingIn(trails).map((trail) => trail.frame)).toEqual([1])
    expect(worstOf(trails).frame).toBe(1)
    expect(tellTrails(trails, MOST)).toBe(
      [
        'of 3 frames 1 are apart and 1 are not measured',
        '  frame 1: our title moved 10.0, the web page’s words 7.0',
        '  frame 2: our title moved 10.0, the web page’s words not measured',
      ].join('\n'),
    )
  })
})
