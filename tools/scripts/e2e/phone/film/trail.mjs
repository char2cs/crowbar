const LEAST_STEP = 5
const FRAMES_TOLD = 12

export function edgeIn(pixels, { width, rows }) {
  const found = { x: null, step: LEAST_STEP }
  for (let x = 1; x < width; x += 1) {
    const step = steadyStep(pixels, { x, width, rows })
    if (step > found.step) Object.assign(found, { x, step })
  }
  return found.x
}

export function trailsIn(ours, webs, { width, rows, scale }) {
  const size = width * rows
  const count = Math.min(ours.length, webs.length) / size
  const trails = Array.from({ length: Math.floor(count) }, (_, frame) => {
    const part = (film) => film.subarray(frame * size, (frame + 1) * size)
    const edges = [ours, webs].map((film) => edgeIn(part(film), { width, rows }))
    const [our, web] = edges.map((edge) => (edge === null ? null : edge / scale))
    return { frame, ours: our, web, apart: apart(edges, width, scale) }
  })
  return trails.filter((trail) => trail.apart !== null)
}

const isWhole = ({ ours, web }) => ours !== null && web !== null

export function worstOf(trails) {
  const whole = trails.filter(isWhole)
  const told = whole.length ? whole : trails
  return told.reduce((worst, trail) => (trail.apart > worst.apart ? trail : worst))
}

export function tellTrails(trails, most) {
  const late = trails.filter((trail) => trail.apart > most)
  const lines = late.slice(0, FRAMES_TOLD).map(({ frame, ours, web }) => {
    const [our, theirs] = [ours, web].map((edge) => edge?.toFixed(1) ?? 'not seen')
    return `  frame ${frame}: our edge at ${our}, the web page’s at ${theirs}`
  })
  const half = late.filter((trail) => !isWhole(trail)).length
  const count = `${late.length} of ${trails.length} frames are apart, in ${half} one edge was not seen`
  return [count, ...lines].join('\n')
}

function steadyStep(pixels, { x, width, rows }) {
  let least = Infinity
  let sign = 0
  for (let row = 0; row < rows; row += 1) {
    const at = row * width + x
    const step = pixels[at] - pixels[at - 1]
    sign ||= Math.sign(step)
    least = Math.min(least, step * sign)
  }
  return least
}

function apart([ours, web], width, scale) {
  if (ours !== null && web !== null) return Math.abs(ours - web) / scale
  const seen = ours ?? web
  return seen === null ? null : Math.min(seen, width - seen) / scale
}
