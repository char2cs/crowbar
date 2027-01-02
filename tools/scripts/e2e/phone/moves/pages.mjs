export function isWhole(part, { area }) {
  const end = part.area.x + part.area.width
  return part.area.x >= area.x && end <= area.x + area.width + 1 && part.area.width > 0
}
