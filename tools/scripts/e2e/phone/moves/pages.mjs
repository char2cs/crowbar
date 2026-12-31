const LEAST = [
  ['threads', 300],
  ['thread', 380],
  ['code', 420],
  ['files', 260],
]

export function pagesBeside(opened, width) {
  const last = LEAST.findIndex(([name]) => name === opened)
  const names = []
  let room = width
  for (const [name, least] of LEAST.slice(0, last + 1).reverse()) {
    room -= least
    if (names.length && room < 0) break
    names.unshift(name)
  }
  return names
}

export function isWhole(part, { area }) {
  const end = part.area.x + part.area.width
  return part.area.x >= area.x && end <= area.x + area.width + 1 && part.area.width > 0
}
