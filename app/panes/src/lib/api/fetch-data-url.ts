interface Settle {
  resolve: (url: string) => void
  reject: (reason: unknown) => void
}

const ABORT_EVENT = 'abort'

function readInto(blob: Blob, signal: AbortSignal | undefined, settle: Settle) {
  if (signal?.aborted) return settle.reject(signal.reason)
  const reader = new FileReader()
  const onAbort = () => {
    reader.abort()
    settle.reject(signal?.reason)
  }
  const done = () => signal?.removeEventListener(ABORT_EVENT, onAbort)
  signal?.addEventListener(ABORT_EVENT, onAbort, { once: true })
  reader.onload = () => {
    done()
    settle.resolve(String(reader.result))
  }
  reader.onerror = () => {
    done()
    settle.reject(reader.error ?? new Error('failed to read blob'))
  }
  reader.readAsDataURL(blob)
}

function blobToDataUrl(blob: Blob, signal?: AbortSignal): Promise<string> {
  return new Promise((resolve, reject) => readInto(blob, signal, { resolve, reject }))
}

export async function fetchDataUrl(url: string, signal?: AbortSignal): Promise<string | null> {
  try {
    const response = await fetch(url, { signal })
    if (!response.ok) return null
    return await blobToDataUrl(await response.blob(), signal)
  } catch {
    return null
  }
}
