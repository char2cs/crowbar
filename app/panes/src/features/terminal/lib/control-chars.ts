const C0_MAX = 31
const DELETE = 127
const C1_CSI = 155

function isControlCode(code: number): boolean {
  return code <= C0_MAX || code === DELETE || code === C1_CSI
}

export function stripControlChars(input: string): string {
  return [...input].filter((ch) => !isControlCode(ch.charCodeAt(0))).join('')
}
