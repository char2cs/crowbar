const FNV_OFFSET_BASIS = 0x811c9dc5

const FNV_PRIME = 0x01000193

const RADIX = 36

export function textHash(text: string): string {
  let hash = FNV_OFFSET_BASIS
  for (const character of text) {
    hash = Math.imul(hash ^ (character.codePointAt(0) ?? 0), FNV_PRIME)
  }
  return `${text.length}:${(hash >>> 0).toString(RADIX)}`
}
