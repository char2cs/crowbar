import type { MouseEvent } from 'react'
import type { SlotAttachmentType } from '@/sdk/slot/slot-attachment-type'
import { slotGlyphOf } from './slot-icon'
import { useSlotFeed } from './slot-feed'
import { ATTACHMENT_BOX_CLASS } from '@/features/agent/composer/plate/attachments/attachment-box'

const CHIP_ICON_PX = 28

interface ExtensionAttachmentChipProps {
  typeId: string
  blobKey: string
}

function useAttachmentType(typeId: string): SlotAttachmentType | undefined {
  return useSlotFeed((state) => state.attachmentTypes.find((type) => type.id === typeId))
}

function ChipContent({ typeId, type }: { typeId: string; type?: SlotAttachmentType }) {
  const { Icon: Glyph } = slotGlyphOf(type?.icon)
  return (
    <>
      <Glyph size={CHIP_ICON_PX} className="shrink-0 text-muted-foreground" />
      <span className="line-clamp-2 w-full break-words px-1 font-medium text-foreground text-xs">
        {type?.title ?? typeId}
      </span>
      {!type && <span className="text-[11px] text-muted-foreground">unavailable</span>}
    </>
  )
}

function keepSelection(event: MouseEvent) {
  event.preventDefault()
}

export function ExtensionAttachmentChip({ typeId, blobKey }: ExtensionAttachmentChipProps) {
  const type = useAttachmentType(typeId)
  const openAttachment = useSlotFeed((state) => state.openAttachment)
  if (!type) {
    return (
      <span className={ATTACHMENT_BOX_CLASS} data-unavailable>
        <ChipContent typeId={typeId} />
      </span>
    )
  }
  return (
    <button
      type="button"
      contentEditable={false}
      className={ATTACHMENT_BOX_CLASS}
      onMouseDown={keepSelection}
      onClick={() => openAttachment(type, blobKey)}
    >
      <ChipContent typeId={typeId} type={type} />
    </button>
  )
}
