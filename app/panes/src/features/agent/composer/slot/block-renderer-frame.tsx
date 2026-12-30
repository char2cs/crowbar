import { useState } from 'react'
import type { SlotBlockRenderer } from '@/sdk/slot/feed/slot-block-renderer'

const FRAME_SANDBOX = 'allow-scripts'

function bundleUrl({ extensionId, entry }: SlotBlockRenderer): string {
  return new URL(`/panes/ext/${extensionId}/${entry}`, window.location.href).href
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
  const bundle = bundleUrl(renderer)
  return (
    <BundleFrame key={bundle} title={`${renderer.lang} block`} bundle={bundle} source={source} />
  )
}
