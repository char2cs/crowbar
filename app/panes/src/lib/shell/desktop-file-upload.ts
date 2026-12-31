import type { UploadLimit } from '@/lib/file/upload-limit'
import { UserFacingError } from '@/lib/errors/user-facing-error'
import { shellConfig } from '@/sdk/shell/shell-config'

const TOO_LARGE = 'too-large'
const HTTP_PAYLOAD_TOO_LARGE = 413

type Read = Response | typeof TOO_LARGE

const DROPPED_FILE_PATH = '/__crowbar/dropped-file'

export const fileNameOf = (path: string): string => path.split(/[\\/]/).pop() || 'file'

export async function readDesktopFile(
  { path, name }: { path: string; name: string },
  limit: UploadLimit,
): Promise<File> {
  const tooLarge = () => new UserFacingError(`${name} is larger than the ${limit.label} limit`)
  const unreadable = (cause?: unknown) =>
    new UserFacingError(`could not read ${name} to send it to the remote host`, { cause })
  const read = await readDropped(path, limit).catch((err: unknown) => {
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
