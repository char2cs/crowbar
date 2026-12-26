import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { apiFetch } from '@/lib/api/fetch'
import { encodeMultipart, readDesktopFile } from '@/lib/shell/desktop-file-upload'
import { splitHostPath } from '@/lib/host/host-path'

const BYTES_PER_MEBIBYTE = 1024 * 1024
const ICON_LIMIT_MEBIBYTES = 2
const ICON_LIMIT = {
  bytes: ICON_LIMIT_MEBIBYTES * BYTES_PER_MEBIBYTE,
  label: `${ICON_LIMIT_MEBIBYTES} MB icon`,
}

const PUT = 'PUT'

function putLocalIconPath(url: string, path: string) {
  return apiFetch(url, {
    method: PUT,
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ path }),
  })
}

async function putRemoteIconFile(url: string, path: string) {
  const image = await readDesktopFile(path, ICON_LIMIT)
  const { body, contentType } = await encodeMultipart({}, 'icon', image)
  await apiFetch(url, { method: PUT, headers: { 'Content-Type': contentType }, body })
}

export async function putIconFile(url: string, path: string): Promise<void> {
  if (splitHostPath(url).hostId === LOCAL_HOST.id) {
    await putLocalIconPath(url, path)
    return
  }
  await putRemoteIconFile(url, path)
}
