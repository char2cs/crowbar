const CTRL_RANGE_START = 64
const CTRL_RANGE_END = 95

export function ctrlChord(char: string): string | null {
  const code = char.toUpperCase().charCodeAt(0)
  const inRange = code >= CTRL_RANGE_START && code <= CTRL_RANGE_END
  return inRange ? String.fromCharCode(code - CTRL_RANGE_START) : null
}
