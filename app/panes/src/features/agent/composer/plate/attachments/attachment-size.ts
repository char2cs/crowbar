const UNITS = ['KB', 'MB', 'GB', 'TB']
const BYTES_PER_UNIT = 1024
const WHOLE_DIGITS_FROM = 10

interface Scaled {
  value: number
  unitIndex: number
}

const isMeasurable = (bytes: number | null): bytes is number =>
  bytes !== null && Number.isFinite(bytes) && bytes >= 0

function scaled(value: number, unitIndex: number): Scaled {
  const lastUnit = unitIndex === UNITS.length - 1
  if (value < BYTES_PER_UNIT || lastUnit) return { value, unitIndex }
  return scaled(value / BYTES_PER_UNIT, unitIndex + 1)
}

export function formatAttachmentSize(bytes: number | null): string | null {
  if (!isMeasurable(bytes)) return null
  if (bytes < BYTES_PER_UNIT) return `${bytes} bytes`
  const { value, unitIndex } = scaled(bytes / BYTES_PER_UNIT, 0)
  return `${value.toFixed(value >= WHOLE_DIGITS_FROM ? 1 : 2)} ${UNITS[unitIndex]}`
}
