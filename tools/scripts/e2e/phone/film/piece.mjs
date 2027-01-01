const LINES = 6
const INK = 40
const SURE = 0.8
const LEAST_SEEN = 0.5
const DRIFT_UNDER_A_PAGE = 0.3

export function stepsIn(pixels, { width, rows }) {
  const steps = new Float32Array(width * LINES)
  const size = Math.floor(rows / LINES)
  for (let at = 0; at < width * size * LINES; at += 1) {
    const [x, row] = [at % width, Math.floor(at / width)]
    if (x) steps[Math.floor(row / size) * width + x] += pixels[at] - pixels[at - 1]
  }
  return steps
}

export function pieceOf(steps, { width, from, to }) {
  const inked = []
  for (let x = Math.max(1, from); x < Math.min(width, to); x += 1)
    if (inkAt(steps, { x, width }) > INK) inked.push(x)
  if (!inked.length) throw new Error(`nothing is drawn between ${from} and ${to}`)
  const piece = { steps, width, from: inked[0], to: inked.at(-1) + 1 }
  return { ...piece, ink: inkIn(piece) }
}

export function shiftOf(piece, steps) {
  let best = { shift: null, alike: SURE }
  const first = -Math.ceil(piece.width * DRIFT_UNDER_A_PAGE)
  for (let shift = first; shift < piece.width; shift += 1) {
    if (!isSeenAt(piece, shift)) continue
    const alike = likeness(piece, steps, shift)
    if (alike > best.alike) best = { shift, alike }
  }
  return best.shift
}

export const isSeenAt = (piece, shift) => inkIn(seenPart(piece, shift)) >= piece.ink * LEAST_SEEN

export function reachOf(pieces, way) {
  let shift = 0
  const isNextSeen = () => pieces.every((piece) => isSeenAt(piece, shift + way))
  while (Math.abs(shift) < pieces[0].width && isNextSeen()) shift += way
  return Math.abs(shift)
}

function seenPart(piece, shift) {
  const covered = shift < 0 ? Math.floor(-shift / DRIFT_UNDER_A_PAGE) : 0
  const end = piece.width - covered - shift
  return { ...piece, from: Math.max(piece.from, 1 - shift), to: Math.min(piece.to, end) }
}

function inkIn({ steps, width, from, to }) {
  let ink = 0
  for (let x = from; x < to; x += 1) ink += inkAt(steps, { x, width })
  return ink
}

function inkAt(steps, { x, width }) {
  let ink = 0
  for (let line = 0; line < LINES; line += 1) ink += Math.abs(steps[line * width + x])
  return ink
}

function likeness(piece, steps, shift) {
  const { from, to, width } = seenPart(piece, shift)
  let [both, one, other] = [0, 0, 0]
  for (let at = 0; at < (to - from) * LINES; at += 1) {
    const place = Math.floor(at / (to - from)) * width + from + (at % (to - from))
    const [was, is] = [piece.steps[place], steps[place + shift]]
    both += was * is
    one += was * was
    other += is * is
  }
  return both / Math.sqrt(one * other || 1)
}
