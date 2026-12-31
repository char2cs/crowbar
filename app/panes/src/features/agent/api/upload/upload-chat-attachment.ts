import { JSON_HEADERS } from '@/features/agent/api/json-headers'
import { nanoid } from 'nanoid'
import { chatBase } from '@/features/agent/api/chat/agent-chat-reads'
import { uploadInChunks } from '@/features/agent/api/upload/upload-chunked'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { apiFetchRaw } from '@/lib/api/fetch'
import { fileNameOf, readDesktopFile } from '@/lib/shell/desktop-file-upload'
import { splitHostPath } from '@/lib/host/host-path'
import type { UploadedChatAttachment } from '@/features/agent/api/upload/uploaded-chat-attachment'
import type { UploadChatAttachmentOptions } from '@/features/agent/api/upload/upload-chat-attachment-options'

interface UploadAttachmentResponseBody {
  data: { ref: string; size: number; contentType: string }
}

export async function uploadChatAttachment(
  uploadOptions: UploadChatAttachmentOptions,
): Promise<UploadedChatAttachment> {
  const { wsId, chatId, input, id = nanoid(), ...options } = uploadOptions
  const base = chatBase(wsId)
  const path = `${base}/${encodeURIComponent(chatId)}/attachments`
  const file = 'file' in input ? input.file : await fileForRemoteChat(base, input)
  const filename = 'file' in input ? input.file.name : (input.name ?? fileNameOf(input.path))
  const response = file
    ? await uploadInChunks(`${path}/uploads`, file, id, options)
    : await apiFetchRaw(path, {
        method: 'POST',
        headers: JSON_HEADERS,
        body: JSON.stringify({ path: (input as { path: string }).path, id }),
        signal: options.signal,
      })
  const { data } = (await response.json()) as UploadAttachmentResponseBody
  return { ref: data.ref, filename, size: data.size, contentType: data.contentType }
}

const BYTES_PER_KB = 1024
const BYTES_PER_MB = BYTES_PER_KB * BYTES_PER_KB
const MAX_ATTACHMENT_MB = 25
export const ATTACHMENT_LIMIT = {
  bytes: MAX_ATTACHMENT_MB * BYTES_PER_MB,
  label: `${MAX_ATTACHMENT_MB} MB attachment`,
}

async function fileForRemoteChat(
  base: string,
  { path, name = fileNameOf(path) }: { path: string; name?: string },
): Promise<File | null> {
  if (splitHostPath(base).hostId === LOCAL_HOST.id) return null
  return readDesktopFile({ path, name }, ATTACHMENT_LIMIT)
}
