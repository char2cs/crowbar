const LEAST_STEP = 5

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
    return apart(edges, width, scale)
  })
  return trails.filter((trail) => trail !== null)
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
