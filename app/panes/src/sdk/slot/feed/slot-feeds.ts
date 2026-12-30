import type { ShellFrame } from '../../shell/shell-frame.js'
import type { SlotFooter } from '../footer/slot-footer.js'
import type { SlotFooterState } from '../footer/slot-footer-state.js'
import type { SlotNotice } from '../footer/slot-notice.js'
import type { SlotAttachmentType } from '../slot-attachment-type.js'
import type { SlotChip } from '../slot-chip.js'
import type { SlotComposerAction } from '../slot-composer-action.js'
import type { SlotBlockRenderer } from './slot-block-renderer.js'
import { SlotFeed } from './slot-feed.js'

export class SlotFeeds {
  readonly chips = new SlotFeed<SlotChip[]>([])
  readonly notices = new SlotFeed<SlotNotice[]>([])
  readonly footers = new SlotFeed<SlotFooter[]>([])
  readonly footerStates = new SlotFeed<SlotFooterState>({ waiting: [], didNotAnswer: [] })
  readonly composerActions = new SlotFeed<SlotComposerAction[]>([])
  readonly attachmentTypes = new SlotFeed<SlotAttachmentType[]>([])
  readonly blockRenderers = new SlotFeed<SlotBlockRenderer[]>([])

  receive(frame: ShellFrame): void {
    if (frame.kind === 'slot.thread-header.chips') this.chips.set(frame.items)
    if (frame.kind === 'slot.thread.notices') this.notices.set(frame.items)
    if (frame.kind === 'slot.new-thread.footer') this.footers.set(frame.items)
    if (frame.kind === 'slot.composer.actions') this.composerActions.set(frame.items)
    if (frame.kind === 'slot.attachment-types') this.attachmentTypes.set(frame.items)
    if (frame.kind === 'slot.block-renderers') this.blockRenderers.set(frame.items)
    if (frame.kind === 'slot.new-thread.footer.state') {
      const { waiting, didNotAnswer } = frame
      this.footerStates.set({ waiting, didNotAnswer })
    }
  }

  forget(): void {
    const feeds = [
      this.chips,
      this.notices,
      this.footers,
      this.footerStates,
      this.composerActions,
      this.attachmentTypes,
      this.blockRenderers,
    ]
    feeds.forEach((feed) => feed.forget())
  }
}
