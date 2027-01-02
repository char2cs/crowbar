import { isSeenAt, pieceOf, reachOf, shiftOf, stepsIn } from './piece.mjs'

const FRAMES_TOLD = 12
const PARTS = 3

export function trailsIn(films, { width, rows, scale, spans }) {
  const size = { width, rows }
  const count = Math.floor(Math.min(...films.map((film) => film.length)) / (width * rows))
  const pieces = films.map((film, at) =>
    pieceOf(stepsIn(frameOf(film, 0, size), size), { width, ...spans[at] }),
  )
  const moved = films.map((film, at) => shiftsIn(film, pieces[at], { ...size, count }))
  const reach = { away: reachOf(pieces, 1), under: reachOf(pieces, -1) }
  const trails = Array.from({ length: count }, (_, frame) =>
    trailOf({ frame, shifts: moved.map((shifts) => shifts[frame]), pieces, scale, reach }),
  )
  return trails.filter(Boolean)
}

const frameOf = (film, at, { width, rows }) =>
  film.subarray(at * width * rows, (at + 1) * width * rows)

function shiftsIn(film, piece, { count, ...size }) {
  const shifts = []
  for (let at = 0; at < count; at += 1) {
    const pixels = frameOf(film, at, size)
    const isStill = at > 0 && pixels.equals(frameOf(film, at - 1, size))
    shifts.push(isStill ? shifts.at(-1) : shiftOf(piece, stepsIn(pixels, size)))
  }
  return shifts
}

function trailOf({ frame, shifts, pieces, scale, reach }) {
  const known = shifts.find((shift) => shift !== null)
  if (known === undefined || !pieces.every((piece) => isSeenAt(piece, known))) return null
  const [ours, web] = shifts.map((shift) => (shift === null ? null : shift / scale))
  const isMeasured = ours !== null && web !== null
  const share = Math.abs(known) / (known < 0 ? reach.under : reach.away)
  return { frame, ours, web, share, apart: isMeasured ? Math.abs(ours - web) : null }
}

const isMeasured = (trail) => trail.apart !== null

export function measuredIn(trails) {
  const moving = trails.filter((trail) => isMeasured(trail) && trail.share > 0)
  const partOf = ({ share }) => Math.min(Math.floor(share * PARTS), PARTS - 1)
  return Array.from({ length: PARTS }, (_, part) => {
    return moving.filter((trail) => partOf(trail) === part).length
  })
}

export const isMeasuredBy = (trails, least) =>
  measuredIn(trails).every((count, part) => count >= least[part])

export const lostIn = (trails) => trails.filter((trail) => !isMeasured(trail))

export const wrongIn = (trails, most) => trails.filter((trail) => trail.apart > most)

export const worstOf = (wrong) =>
  wrong.reduce((worst, trail) => (trail.apart > worst.apart ? trail : worst))

export function tellTrails(trails, most) {
  const [wrong, lost] = [wrongIn(trails, most), lostIn(trails)]
  const lines = [...wrong, ...lost].slice(0, FRAMES_TOLD).map(({ frame, ours, web }) => {
    const [our, theirs] = [ours, web].map((moved) => moved?.toFixed(1) ?? 'not measured')
    return `  frame ${frame}: our title moved ${our}, the web page’s words ${theirs}`
  })
  const counts = [
    `of ${trails.length} frames ${wrong.length} are apart and ${lost.length} are not measured`,
    `measured at the beginning, in the middle and at the end: ${measuredIn(trails).join(', ')}`,
  ]
  return [...counts, ...lines].join('\n')
}
