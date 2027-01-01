import { useMemo, useSyncExternalStore } from 'react'
import { readLocal, removeLocal, writeLocal } from '@/lib/persistence/local-storage'

export interface LocalRecord<Value> {
  read: (id: string) => Value | null
  write: (id: string, value: Value) => void
  forget: (id: string) => void
  useValue: (id: string) => Value | null
}

export function createLocalRecord<Value>(prefix: string): LocalRecord<Value> {
  const listeners = new Set<() => void>()
  const keyOf = (id: string) => `${prefix}:${encodeURIComponent(id)}`
  const stored = (id: string) => readLocal(keyOf(id))
  const parsed = (found: string | null) => (found ? (JSON.parse(found) as Value) : null)
  const tell = () => listeners.forEach((listener) => listener())
  function listen(listener: () => void): () => void {
    listeners.add(listener)
    return () => listeners.delete(listener)
  }
  function write(id: string, value: Value): void {
    writeLocal(keyOf(id), JSON.stringify(value))
    tell()
  }
  function forget(id: string): void {
    removeLocal(keyOf(id))
    tell()
  }
  function useValue(id: string): Value | null {
    const found = useSyncExternalStore(listen, () => stored(id))
    return useMemo(() => parsed(found), [found])
  }
  return { read: (id) => parsed(stored(id)), write, forget, useValue }
}
