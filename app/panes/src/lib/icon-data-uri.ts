import { useEffect, useSyncExternalStore } from 'react'

const MAX_BYTES = 256 * 1024

const read = new Map<string, string | null>()
const listeners = new Set<() => void>()
let version = 0

function settle(url: string, data: string | null) {
  read.set(url, data)
  version += 1
  listeners.forEach((listener) => listener())
}

async function load(url: string) {
  read.set(url, null)
  try {
    const res = await fetch(url)
    const blob = res.ok ? await res.blob() : null
    if (!blob || blob.size > MAX_BYTES) return settle(url, null)
    const data = await new Promise<string>((resolve, reject) => {
      const reader = new FileReader()
      reader.onload = () => resolve(String(reader.result))
      reader.onerror = () => reject(reader.error ?? new Error('icon read failed'))
      reader.readAsDataURL(blob)
    })
    settle(url, data)
  } catch {
    settle(url, null)
  }
}

const subscribe = (listener: () => void) => {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export function useIconDataUris(urls: readonly string[]): ReadonlyMap<string, string | null> {
  useSyncExternalStore(subscribe, () => version)
  const key = urls.join('\n')
  useEffect(() => {
    for (const url of key.split('\n')) if (url && !read.has(url)) void load(url)
  }, [key])
  return read
}
