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
  const [first] = useState(source)
  const [loaded, setLoaded] = useState(false)
  return (
    <iframe
      title={title}
      src={`${bundle}${sourceFragment(loaded ? source : first)}`}
      sandbox={FRAME_SANDBOX}
      onLoad={() => setLoaded(true)}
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
