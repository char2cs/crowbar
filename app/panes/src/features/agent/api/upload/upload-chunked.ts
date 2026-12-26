import { CONTENT_TYPE, JSON_HEADERS } from '@/features/agent/api/json-headers'
import { apiFetchRaw } from '@/lib/api/fetch'

const OCTET_HEADERS = { [CONTENT_TYPE]: 'application/octet-stream' }

const BYTES_PER_KB = 1024
const CHUNK_BYTES = BYTES_PER_KB * BYTES_PER_KB

interface ChunkedOptions {
  onProgress?: (loaded: number, total: number) => void
  signal?: AbortSignal
}

const heldBytes = async (response: Response) =>
  ((await response.json()) as { data: { received: number } }).data.received

const put = (
  upload: string,
  offset: number,
  chunk: Uint8Array<ArrayBuffer>,
  signal?: AbortSignal,
) =>
  apiFetchRaw(`${upload}?offset=${offset}`, {
    method: 'PUT',
    headers: OCTET_HEADERS,
    body: chunk,
    signal,
  })

async function sendChunks(upload: string, file: File, start: number, options: ChunkedOptions) {
  let held = start
  while (held < file.size) {
    const chunk = new Uint8Array(await file.slice(held, held + CHUNK_BYTES).arrayBuffer())
    held = await heldBytes(await put(upload, held, chunk, options.signal))
    options.onProgress?.(held, file.size)
  }
}

export async function uploadInChunks(
  uploads: string,
  file: File,
  id: string,
  options: ChunkedOptions,
): Promise<Response> {
  const { onProgress, signal } = options
  const upload = `${uploads}/${encodeURIComponent(id)}`
  const json = (path: string, method: string, body: object) =>
    apiFetchRaw(path, {
      method,
      headers: JSON_HEADERS,
      body: JSON.stringify(body),
      signal,
    })
  try {
    const started = await heldBytes(
      await json(uploads, 'POST', { id, fileName: file.name, size: file.size }),
    )
    onProgress?.(started, file.size)
    await sendChunks(upload, file, started, options)
    return await json(`${upload}/complete`, 'POST', { fileName: file.name, size: file.size })
  } catch (err) {
    if (signal?.aborted) await discardStaged(upload)
    throw err
  }
}

async function discardStaged(upload: string): Promise<void> {
  try {
    await apiFetchRaw(upload, { method: 'DELETE' })
  } catch (err) {
    console.warn('could not discard a cancelled upload', err)
  }
}
