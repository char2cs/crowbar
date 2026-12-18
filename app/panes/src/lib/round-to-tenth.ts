const TENTHS_PER_UNIT = 10

export function roundToTenth(value: number): number {
  return Math.round(value * TENTHS_PER_UNIT) / TENTHS_PER_UNIT
}
