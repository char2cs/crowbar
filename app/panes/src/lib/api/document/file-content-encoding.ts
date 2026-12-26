import type { FileContentPayload } from '@/lib/api/document/file-content-payload'

export function decodeFileContent(payload: FileContentPayload): string {
  if (payload.encoding === 'base64') return atob(payload.content)
  return payload.content
}
