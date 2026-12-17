import { CONTENT_TYPE, JSON_HEADERS } from '@/features/agent/api/json-headers'
import { nanoid } from 'nanoid'
import { chatBase } from '@/features/agent/api/agent-chat-reads'
import { CHUNK_BYTES, uploadInChunks } from '@/features/agent/api/upload-chunked'
import { LOCAL_HOST } from '@/features/hosts/types'
import { apiFetchRaw } from '@/lib/api/fetch'
import { encodeMultipart, fileNameOf, readDesktopFile } from '@/lib/desktop-file-upload'
import { splitHostPath } from '@/lib/host-path'
import type { UploadedChatAttachment } from '@/features/agent/api/uploaded-chat-attachment'
import type { UploadChatAttachmentInput } from '@/features/agent/api/upload-chat-attachment-input'
import type { UploadOptions } from '@/features/agent/api/upload-options'

const FILE = 'file'

interface UploadAttachmentResponseBody {
  data: { ref: string; size: number; contentType: string }
}

export async function uploadChatAttachment(
  wsId: string,
  chatId: string,
  input: UploadChatAttachmentInput,
  id: string = nanoid(),
  options: UploadOptions = {},
): Promise<UploadedChatAttachment> {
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
