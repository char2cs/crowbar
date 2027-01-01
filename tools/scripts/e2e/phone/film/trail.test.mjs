import { describe, expect, test } from 'bun:test'
import { edgeIn, tellTrails, trailsIn, worstOf } from './trail.mjs'

const SIDES = { width: 120, rows: 6 }
const SHORT_LINES = 4

function picture(edge, { letter } = {}) {
  const pixels = new Uint8Array(SIDES.width * SIDES.rows).fill(240)
  for (let at = 0; at < pixels.length; at += 1) {
    const [x, row] = [at % SIDES.width, Math.floor(at / SIDES.width)]
    if (edge !== null && x < edge) pixels[at] = 210
    if (x === letter && row < SHORT_LINES) pixels[at] = 0
  }
  return pixels
}

const film = (...pictures) => Buffer.concat(pictures)

describe('the edge of a page', () => {
  test.each([
    ['where the page begins', picture(40), 40],
    ['not at a letter, which is shorter', picture(40, { letter: 80 }), 40],
    ['nowhere while the page fills the screen', picture(null, { letter: 80 }), null],
  ])('%s', (_, pixels, edge) => {
    expect(edgeIn(pixels, SIDES)).toBe(edge)
  })
})

describe('how far a web page trails behind ours', () => {
  const seen = (ours, webs) => trailsIn(ours, webs, { ...SIDES, scale: 3 })
  const trails = (ours, webs) => seen(ours, webs).map((trail) => trail.apart)

  test('frame by frame, in points', () => {
    const ours = film(picture(30), picture(60), picture(90))
    const webs = film(picture(30), picture(57), picture(60))
    expect(trails(ours, webs)).toEqual([0, 1, 10])
  })

  test('one that has left the screen or not begun is compared with the side of the screen, and no edge is no frame', () => {
    const ours = film(picture(null), picture(12), picture(null), picture(117))
    const webs = film(picture(null), picture(null), picture(60), picture(null))
    expect(trails(ours, webs)).toEqual([4, 20, 1])
  })

  test('it is told which of the two is ahead, and when one was not seen', () => {
    const ours = film(picture(30), picture(60), picture(90))
    const webs = film(picture(30), picture(30), picture(null))
    expect(tellTrails(seen(ours, webs), 1)).toBe(
      [
        '2 of 3 frames are apart, in 1 one edge was not seen',
        '  frame 1: our edge at 20.0, the web page’s at 10.0',
        '  frame 2: our edge at 30.0, the web page’s at not seen',
      ].join('\n'),
    )
  })

  test.each([
    [
      'the farthest of those with both edges',
      [
        [10, 30],
        [10, 12],
        [90, null],
      ],
      0,
    ],
    [
      'the farthest when none has both',
      [
        [20, null],
        [45, null],
        [null, 30],
      ],
      1,
    ],
  ])('the picture to look at is %s', (_, edges, wanted) => {
    const [ours, webs] = [0, 1].map((side) => film(...edges.map((pair) => picture(pair[side]))))
    expect(worstOf(seen(ours, webs)).frame).toBe(wanted)
  })
})
