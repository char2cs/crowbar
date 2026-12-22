import { useContext, useState } from 'react'
import { apiBaseFor } from '@/lib/api/fetch'
import { useResolvedHost } from '@/lib/host/host-resolve'
import { LinkWorkspaceContext } from '@/lib/markdown/markdown-link'
import { isTauri } from '@/lib/native/tauri-runtime'
import type { SlotBlockRenderer } from '@/sdk/slot/feed/slot-block-renderer'

const FRAME_SANDBOX = 'allow-scripts'

function useBundleUrl({ extensionId, entry }: SlotBlockRenderer): string | null {
  const wsId = useContext(LinkWorkspaceContext)
  const hostId = useResolvedHost({ wsId: wsId ?? '' })
  if (!isTauri()) {
    return new URL(`/panes/ext/${extensionId}/${entry}`, window.location.href).href
  }
  return hostId === null ? null : `${apiBaseFor(hostId)}/v1/ext/${extensionId}/ui/${entry}`
}

function sourceFragment(source: string): string {
  return `#source=${encodeURIComponent(source.replace(/\p{Surrogate}/gu, '\uFFFD'))}`
}

interface BundleFrameProps {
  title: string
  bundle: string
  source: string
}

function BundleFrame({ title, bundle, source }: BundleFrameProps) {
  const newest = `${bundle}${sourceFragment(source)}`
  const [loading, setLoading] = useState<string | null>(() => newest)
  return (
    <iframe
      title={title}
      src={loading ?? newest}
      sandbox={FRAME_SANDBOX}
      onLoad={() => setLoading(null)}
      className="block h-64 w-full border-none"
    />
  )
}

interface BlockRendererFrameProps {
  renderer: SlotBlockRenderer
  source: string
}

export function BlockRendererFrame({ renderer, source }: BlockRendererFrameProps) {
  const bundle = useBundleUrl(renderer)
  if (bundle === null) return null
  return (
    <BundleFrame key={bundle} title={`${renderer.lang} block`} bundle={bundle} source={source} />
  )
}
