import type { SlotBlockRenderer } from '@/sdk/slot/feed/slot-block-renderer'

const FRAME_SANDBOX = 'allow-scripts'

function blockRendererSrc({ extensionId, entry }: SlotBlockRenderer): string {
  return new URL(`/panes/ext/${extensionId}/${entry}`, window.location.href).href
}

export function BlockRendererFrame({ renderer }: { renderer: SlotBlockRenderer }) {
  return (
    <iframe
      title={`${renderer.lang} block`}
      src={blockRendererSrc(renderer)}
      sandbox={FRAME_SANDBOX}
      className="block h-64 w-full border-none"
    />
  )
}
