const ALIKE = 2

export function openingIn(film, { size, times }) {
  const count = Math.min(times.length, Math.floor(film.length / size))
  const frame = (at) => film.subarray(at * size, (at + 1) * size)
  const frames = Array.from({ length: count }, (_, at) => at)
  const begun = frames.find((at) => isOther(frame(at), frame(0)))
  if (begun === undefined) throw new Error(`nothing changed in ${count} frames of the film`)
  const last = frames.findLast((at) => isOther(frame(at), frame(count - 1)))
  return times[last + 1] - times[begun]
}

export const usualOf = (seconds) =>
  seconds.toSorted((one, other) => one - other)[Math.floor(seconds.length / 2)]

function isOther(one, other) {
  let apart = 0
  for (let at = 0; at < one.length; at += 1) apart += Math.abs(one[at] - other[at])
  return apart / one.length > ALIKE
}
