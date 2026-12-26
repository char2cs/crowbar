const BYTES_PER_KB = 1024
const INLINE_ATTACHMENT_MAX_KB = 32
const INLINE_ATTACHMENT_MAX_BYTES = INLINE_ATTACHMENT_MAX_KB * BYTES_PER_KB

export function exceedsInlineSizeCap(text: string): boolean {
  return new TextEncoder().encode(text).byteLength > INLINE_ATTACHMENT_MAX_BYTES
}
