import { useLayoutEffect, type RefObject } from 'react'
import { report } from '@/lib/errors/report'
import { browserApi } from '@/lib/browser/browser-bridge'
import type { BrowserRect } from '@/lib/browser/browser-rect'
import { observeRect } from '@/features/browser/lib/observe-rect'
import { ensureWebview } from '@/features/browser/lib/ensure-webview'
import { useWebviewRegistryStore } from '@/features/browser/stores/webview-registry-store'

function rectOf(node: HTMLElement): BrowserRect {
  const { x, y, width, height } = node.getBoundingClientRect()
  return { x, y, width, height }
}

const after = (created: Promise<unknown>, step: () => Promise<unknown>, action: string) =>
  void created.then(step).catch((err: unknown) => report(err, { action }))

function parkWhenCreated(bufferId: string) {
  const created = useWebviewRegistryStore.getState().get(bufferId)
  if (created) after(created, () => browserApi.park(bufferId), 'Hide the page')
}

interface Options {
  bufferId: string
  hasUrl: boolean
  visible: boolean
  placeholderRef: RefObject<HTMLElement | null>
}

function syncWebview(
  { bufferId, visible }: Pick<Options, 'bufferId' | 'visible'>,
  node: HTMLElement,
) {
  if (!visible) return parkWhenCreated(bufferId)
  const existing = useWebviewRegistryStore.getState().get(bufferId)
  const ready = existing ?? ensureWebview(bufferId, rectOf(node))
  if (!ready) return
  if (existing) after(existing, () => browserApi.unpark(bufferId, rectOf(node)), 'Show the page')
  const resize = () => browserApi.setBounds(bufferId, rectOf(node))
  return observeRect(node, () => after(ready, resize, 'Resize the page'))
}

export function useBrowserWebview({ bufferId, hasUrl, visible, placeholderRef }: Options) {
  useLayoutEffect(() => {
    const node = placeholderRef.current
    if (!hasUrl || !node) return
    return syncWebview({ bufferId, visible }, node)
  }, [bufferId, hasUrl, visible, placeholderRef])

  useLayoutEffect(() => {
    if (!hasUrl) return
    return () => parkWhenCreated(bufferId)
  }, [bufferId, hasUrl])
}
