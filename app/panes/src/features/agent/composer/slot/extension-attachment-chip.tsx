import type { SlotAttachmentType } from '@/sdk/slot-attachment-type'
import { slotGlyphOf } from '@/features/agent/composer/slot/slot-icon'
import { useSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import { ATTACHMENT_BOX_CLASS } from '@/features/agent/composer/plate/attachments/attachment-box'

const CHIP_ICON_PX = 28

interface ExtensionAttachmentChipProps {
  typeId: string
}

function useAttachmentType(typeId: string): SlotAttachmentType | undefined {
  return useSlotFeed((state) => state.attachmentTypes.find((type) => type.id === typeId))
}

export function ExtensionAttachmentChip({ typeId }: ExtensionAttachmentChipProps) {
  const type = useAttachmentType(typeId)
  const { Icon: Glyph } = slotGlyphOf(type?.icon)
  return (
    <span className={ATTACHMENT_BOX_CLASS} data-unavailable={type ? undefined : true}>
      <Glyph size={CHIP_ICON_PX} className="shrink-0 text-muted-foreground" />
      <span className="line-clamp-2 w-full break-words px-1 font-medium text-foreground text-xs">
        {type?.title ?? typeId}
      </span>
      {!type && <span className="text-[11px] text-muted-foreground">unavailable</span>}
    </span>
  )
}
