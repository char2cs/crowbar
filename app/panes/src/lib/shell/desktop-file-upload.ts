import { nanoid } from 'nanoid'
import type { UploadLimit } from '@/lib/file/upload-limit'
import { convertFileSrc, isTauri } from '@/lib/native/tauri-runtime'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import { shellConfig } from '@/sdk/shell/shell-config'

const TOO_LARGE = 'too-large'
const HTTP_PAYLOAD_TOO_LARGE = 413

type Read = Response | typeof TOO_LARGE

const DROPPED_FILE_PATH = '/__crowbar/dropped-file'

export const fileNameOf = (path: string): string => path.split(/[\\/]/).pop() || 'file'

export async function readDesktopFile(path: string, limit: UploadLimit): Promise<File> {
  const name = fileNameOf(path)
  const tooLarge = () => new UserFacingError(`${name} is larger than the ${limit.label} limit`)
  const unreadable = (cause?: unknown) =>
    new UserFacingError(`could not read ${name} to send it to the remote host`, { cause })
  const read = await (isTauri() ? readAsset : readDropped)(path, limit).catch((err: unknown) => {
    throw unreadable(err)
  })
  if (read === TOO_LARGE) throw tooLarge()
  if (!read.ok) throw unreadable()
  const blob = await read.blob()
  if (blob.size > limit.bytes) throw tooLarge()
  return new File([blob], name, { type: blob.type })
}

async function readDropped(path: string, limit: UploadLimit): Promise<Read> {
  const config = shellConfig()
  if (!config) throw new Error('this page is not hosted by the shell')
  const res = await fetch(`${config.api}${DROPPED_FILE_PATH}`, {
    method: 'POST',
    headers: { 'content-type': 'application/json' },
    body: JSON.stringify({ path, limit: limit.bytes }),
  })
  return res.status === HTTP_PAYLOAD_TOO_LARGE ? TOO_LARGE : res
}

async function readAsset(path: string, limit: UploadLimit): Promise<Read> {
  const src = convertFileSrc(path)
  const size = await sizeOf(src)
  if (size !== null && size > limit.bytes) return TOO_LARGE
  return fetch(src)
}

async function sizeOf(src: string): Promise<number | null> {
  try {
    const head = await fetch(src, { method: 'HEAD' })
    return head.ok ? Number(head.headers.get('content-length')) : null
  } catch {
    return null
  }
}

export async function encodeMultipart(
  fields: Record<string, string>,
  fileField: string,
  file: File,
): Promise<{ body: Uint8Array<ArrayBuffer>; contentType: string }> {
  const boundary = `----crowbarUpload${nanoid()}`
  const encoder = new TextEncoder()
  const fieldParts = Object.entries(fields).map(
    ([name, value]) =>
      `--${boundary}\r\nContent-Disposition: form-data; name="${name}"\r\n\r\n${value}\r\n`,
  )
  const head = encoder.encode(
    fieldParts.join('') +
      `--${boundary}\r\n` +
      `Content-Disposition: form-data; name="${fileField}"; filename="${escapeFormDataValue(file.name)}"\r\n` +
      `Content-Type: ${file.type || 'application/octet-stream'}\r\n\r\n`,
  )
  const tail = encoder.encode(`\r\n--${boundary}--\r\n`)
  const fileBytes = new Uint8Array(await file.arrayBuffer())
  const body = new Uint8Array(head.length + fileBytes.length + tail.length)
  body.set(head, 0)
  body.set(fileBytes, head.length)
  body.set(tail, head.length + fileBytes.length)
  return { body, contentType: `multipart/form-data; boundary=${boundary}` }
}

function escapeFormDataValue(value: string): string {
  return value
    .replace(/\\/g, '\\\\')
    .replace(/"/g, '\\"')
    .replace(/[\r\n]/g, '')
}
