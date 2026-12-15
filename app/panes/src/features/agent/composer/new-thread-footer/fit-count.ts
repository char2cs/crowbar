function sum(widths: number[]): number {
  return widths.reduce((total, width) => total + width, 0)
}

export function fitCount(widths: number[], available: number, reserve: number): number {
  if (sum(widths) <= available) return widths.length
  const running = widths.map((_, at) => sum(widths.slice(0, at + 1)))
  return running.filter((used) => reserve + used <= available).length
}
