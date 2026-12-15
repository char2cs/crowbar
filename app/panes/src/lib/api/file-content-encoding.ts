import type { FileContentPayload } from '@/lib/api/file-content-payload'

export function decodeFileContent(payload: FileContentPayload): string {
  if (payload.encoding === 'base64') return atob(payload.content)
  return payload.content
}
