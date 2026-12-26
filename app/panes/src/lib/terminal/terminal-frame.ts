export type TerminalFrame =
  { exit?: undefined; data: Uint8Array; snapshot: boolean } | { exit: true; code: number }

const FRAME_SNAPSHOT = 1

function decodeBinary(raw: ArrayBuffer): TerminalFrame | null {
  const bytes = new Uint8Array(raw)
  if (bytes.length === 0 || bytes[0] > FRAME_SNAPSHOT) return null
  return { data: bytes.subarray(1), snapshot: bytes[0] === FRAME_SNAPSHOT }
}

function decodeText(raw: string): TerminalFrame | null {
  try {
    const msg = JSON.parse(raw) as { type?: unknown; code?: unknown }
    if (msg.type !== 'exit') return null
    return { exit: true, code: typeof msg.code === 'number' ? msg.code : -1 }
  } catch {
    return null
  }
}

export function decodeFrame(raw: unknown): TerminalFrame | null {
  if (raw instanceof ArrayBuffer) return decodeBinary(raw)
  if (typeof raw !== 'string') return null
  return decodeText(raw)
}
