import { isSeenAt, pieceOf, shiftOf, stepsIn } from './piece.mjs'

const FRAMES_TOLD = 12

export function trailsIn(films, { width, rows, scale, spans }) {
  const size = { width, rows }
  const count = Math.floor(Math.min(...films.map((film) => film.length)) / (width * rows))
  const pieces = films.map((film, at) =>
    pieceOf(stepsIn(frameOf(film, 0, size), size), { width, ...spans[at] }),
  )
  const moved = films.map((film, at) => shiftsIn(film, pieces[at], { ...size, count }))
  const trails = Array.from({ length: count }, (_, frame) =>
    trailOf({ frame, shifts: moved.map((shifts) => shifts[frame]), pieces, scale }),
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

function trailOf({ frame, shifts, pieces, scale }) {
  const known = shifts.find((shift) => shift !== null)
  if (known === undefined || !pieces.every((piece) => isSeenAt(piece, known))) return null
  const [ours, web] = shifts.map((shift) => (shift === null ? null : shift / scale))
  const isMeasured = ours !== null && web !== null
  return { frame, ours, web, apart: isMeasured ? Math.abs(ours - web) : null }
}

const isMeasured = (trail) => trail.apart !== null

export const movingIn = (trails) => trails.filter((trail) => isMeasured(trail) && trail.ours !== 0)

export function wrongIn(trails, most) {
  return trails.filter((trail) => !isMeasured(trail) || trail.apart > most)
}

export function worstOf(trails) {
  const measured = trails.filter(isMeasured)
  const told = measured.length ? measured : trails
  return told.reduce((worst, trail) => (trail.apart > worst.apart ? trail : worst))
}

export function tellTrails(trails, most) {
  const wrong = wrongIn(trails, most)
  const lost = wrong.filter((trail) => !isMeasured(trail)).length
  const lines = wrong.slice(0, FRAMES_TOLD).map(({ frame, ours, web }) => {
    const [our, theirs] = [ours, web].map((moved) => moved?.toFixed(1) ?? 'not measured')
    return `  frame ${frame}: our title moved ${our}, the web page’s words ${theirs}`
  })
  const count = `of ${trails.length} frames ${wrong.length - lost} are apart and ${lost} are not measured`
  return [count, ...lines].join('\n')
}
