import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { apiFetch } from '@/lib/api/fetch'
import { encodeMultipart, readDesktopFile } from '@/lib/bridge/desktop-file-upload'
import { splitHostPath } from '@/lib/host/host-path'

const ICON_LIMIT = { bytes: 2 * 1024 * 1024, label: '2 MB icon' }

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
