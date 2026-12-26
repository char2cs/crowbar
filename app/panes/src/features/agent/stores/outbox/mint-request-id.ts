const UUID_BYTE_COUNT = 16
const VERSION_BYTE = 6
const VARIANT_BYTE = 8
const VERSION_MASK = 0x0f
const VERSION_4 = 0x40
const VARIANT_MASK = 0x3f
const VARIANT_RFC_4122 = 0x80
const HEX_RADIX = 16
const TIME_LOW_END = 8
const TIME_MID_END = 12
const TIME_HIGH_END = 16
const CLOCK_SEQUENCE_END = 20
const NODE_END = 32
const UUID_GROUPS = [
  [0, TIME_LOW_END],
  [TIME_LOW_END, TIME_MID_END],
  [TIME_MID_END, TIME_HIGH_END],
  [TIME_HIGH_END, CLOCK_SEQUENCE_END],
  [CLOCK_SEQUENCE_END, NODE_END],
]

function uuidFromBytes(bytes: Uint8Array): string {
  bytes[VERSION_BYTE] = ((bytes[VERSION_BYTE] ?? 0) & VERSION_MASK) | VERSION_4
  bytes[VARIANT_BYTE] = ((bytes[VARIANT_BYTE] ?? 0) & VARIANT_MASK) | VARIANT_RFC_4122
  const hex = [...bytes].map((value) => value.toString(HEX_RADIX).padStart(2, '0')).join('')
  return UUID_GROUPS.map(([from, to]) => hex.slice(from, to)).join('-')
}

export function mintRequestId(): string {
  if (typeof globalThis.crypto.randomUUID === 'function') return globalThis.crypto.randomUUID()
  return uuidFromBytes(globalThis.crypto.getRandomValues(new Uint8Array(UUID_BYTE_COUNT)))
}
