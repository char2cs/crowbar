import { useMemo, useSyncExternalStore } from 'react'

const MAX_BYTES = 256 * 1024

class IconCache {
  readonly read = new Map<string, string | null>()
  private readonly listeners = new Set<() => void>()
  private version = 0

  private settle(url: string, data: string | null) {
    this.read.set(url, data)
    this.version += 1
    this.listeners.forEach((listener) => listener())
  }

  snapshot = () => this.version

  subscribeFor(key: string) {
    return (listener: () => void) => this.subscribe(key, listener)
  }

  private subscribe(key: string, listener: () => void) {
    this.listeners.add(listener)
    this.requestAll(key)
    return () => {
      this.listeners.delete(listener)
    }
  }

  private requestAll(key: string) {
    for (const url of key.split('\n')) if (url && !this.read.has(url)) void this.load(url)
  }

  private async load(url: string) {
    this.read.set(url, null)
    try {
      this.settle(url, await fetchIcon(url))
    } catch {
      this.settle(url, null)
    }
  }
}

const cache = new IconCache()

function readAsDataUrl(blob: Blob): Promise<string> {
  return new Promise<string>((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(String(reader.result))
    reader.onerror = () => reject(reader.error ?? new Error('icon read failed'))
    reader.readAsDataURL(blob)
  })
}

async function fetchIcon(url: string): Promise<string | null> {
  const res = await fetch(url)
  const blob = res.ok ? await res.blob() : null
  if (!blob || blob.size > MAX_BYTES) return null
  return readAsDataUrl(blob)
}

export function useIconDataUris(urls: readonly string[]): ReadonlyMap<string, string | null> {
  const key = urls.join('\n')
  const subscribe = useMemo(() => cache.subscribeFor(key), [key])
  useSyncExternalStore(subscribe, cache.snapshot)
  return cache.read
}
