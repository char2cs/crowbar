import type { SlotBlockRenderer } from '@/sdk/slot/feed/slot-block-renderer'

const FRAME_SANDBOX = 'allow-scripts'

function blockRendererSrc({ extensionId, entry }: SlotBlockRenderer, source: string): string {
  const bundle = new URL(`/panes/ext/${extensionId}/${entry}`, window.location.href).href
  return `${bundle}#source=${encodeURIComponent(source.replace(/\p{Surrogate}/gu, '\uFFFD'))}`
}

interface BlockRendererFrameProps {
  renderer: SlotBlockRenderer
  source: string
}

export function BlockRendererFrame({ renderer, source }: BlockRendererFrameProps) {
  return (
    <iframe
      title={`${renderer.lang} block`}
      src={blockRendererSrc(renderer, source)}
      sandbox={FRAME_SANDBOX}
      className="block h-64 w-full border-none"
    />
  )
}
