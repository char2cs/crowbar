import type { PaneClient } from '@crowbar/pane-sdk'
import { useEffect, useRef, useState, type ReactNode } from 'react'

export interface RegisteredPageProps {
  client: Pick<PaneClient, 'register' | 'onLifecycle'>
  awaitsMount: boolean
  children: ReactNode
}

export function RegisteredPage({ client, awaitsMount, children }: RegisteredPageProps) {
  const [mounted, setMounted] = useState(false)
  const registered = useRef(false)

  useEffect(() => client.onLifecycle(() => setMounted(true)), [client])

  useEffect(() => {
    if (registered.current) return
    registered.current = true
    client.register()
  }, [client])

  return awaitsMount && !mounted ? null : children
}
