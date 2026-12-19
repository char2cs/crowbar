import { CONTENT_TYPE, JSON_HEADERS } from '@/features/agent/api/json-headers'
import { nanoid } from 'nanoid'
import { chatBase } from '@/features/agent/api/chat/agent-chat-reads'
import { CHUNK_BYTES, uploadInChunks } from '@/features/agent/api/upload/upload-chunked'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { apiFetchRaw } from '@/lib/api/fetch'
<<<<<<< HEAD:app/panes/src/features/agent/api/upload-chat-attachment.ts
import { encodeMultipart, fileNameOf, readDesktopFile } from '@/lib/bridge/desktop-file-upload'
import { splitHostPath } from '@/lib/host/host-path'
import type { UploadedChatAttachment } from '@/features/agent/api/upload/uploaded-chat-attachment'
import type { UploadChatAttachmentOptions } from '@/features/agent/api/upload/upload-chat-attachment-options'
=======
import { encodeMultipart, fileNameOf, readDesktopFile } from '@/lib/bridge/desktop-file-upload'
import { splitHostPath } from '@/lib/host/host-path'
import type { UploadedChatAttachment } from '@/features/agent/api/upload/uploaded-chat-attachment'
import type { UploadChatAttachmentOptions } from '@/features/agent/api/upload/upload-chat-attachment-options'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/api/upload/upload-chat-attachment.ts

const FILE = 'file'

interface UploadAttachmentResponseBody {
  data: { ref: string; size: number; contentType: string }
}

export async function uploadChatAttachment(
  uploadOptions: UploadChatAttachmentOptions,
): Promise<UploadedChatAttachment> {
  const { wsId, chatId, input, id = nanoid(), ...options } = uploadOptions
  const base = chatBase(wsId)
  const path = `${base}/${encodeURIComponent(chatId)}/attachments`
  const file = FILE in input ? input.file : await fileForRemoteChat(base, input.path)
  const filename = FILE in input ? input.file.name : fileNameOf(input.path)
  const response = file
    ? file.size > CHUNK_BYTES
      ? await uploadInChunks(`${path}/uploads`, file, id, options)
      : await postMultipartAttachment(path, file, id, options.signal)
    : await apiFetchRaw(path, {
        method: 'POST',
        headers: JSON_HEADERS,
        body: JSON.stringify({ path: (input as { path: string }).path, id }),
        signal: options.signal,
      })
  const { data } = (await response.json()) as UploadAttachmentResponseBody
  return { ref: data.ref, filename, size: data.size, contentType: data.contentType }
}

const ATTACHMENT_LIMIT = { bytes: 25 * 1024 * 1024, label: '25 MB attachment' }

async function fileForRemoteChat(base: string, path: string): Promise<File | null> {
  if (splitHostPath(base).hostId === LOCAL_HOST.id) return null
  return readDesktopFile(path, ATTACHMENT_LIMIT)
}

async function postMultipartAttachment(
  path: string,
  file: File,
  id: string,
  signal?: AbortSignal,
): Promise<Response> {
  const { body, contentType } = await encodeMultipart({ id }, FILE, file)
  return apiFetchRaw(path, {
    method: 'POST',
    headers: { [CONTENT_TYPE]: contentType },
    body,
    signal,
  })
}
