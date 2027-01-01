import type { Breakpoint } from '../layout/breakpoint.js'
import type { FileDrop } from '../payload/file-drop.js'
import type { LifecycleMessage } from '../pane/lifecycle-message.js'
import type { PairedHost } from '../payload/paired-host.js'
import type { PanelContext } from '../payload/panel-context.js'
import type { RpcAnswer } from '../payload/rpc/rpc-answer.js'
import type { RpcAnswerPart } from '../payload/rpc/rpc-answer-part.js'
import type { SettingValues } from '../payload/setting-values.js'
import type { SlotAttachmentType } from '../slot/slot-attachment-type.js'
import type { SlotBlockRenderer } from '../slot/feed/slot-block-renderer.js'
import type { SlotChip } from '../slot/slot-chip.js'
import type { SlotComposerAction } from '../slot/slot-composer-action.js'
import type { SlotFooter } from '../slot/footer/slot-footer.js'
import type { SlotFooterState } from '../slot/footer/slot-footer-state.js'
import type { SlotNotice } from '../slot/footer/slot-notice.js'
import type { ThemeTokens } from '../theme/theme-tokens.js'
import type { WindowHeader } from '../layout/window-header.js'
import type { ShellPart } from '../around/shell-part.js'
import type { Surroundings } from '../around/surroundings.js'
import type { VisibleHeight } from '../around/visible-height.js'
import type { WishAnswer } from '../wish/answer/wish-answer.js'

export type ShellFrame =
  | ({ kind: 'lifecycle' } & LifecycleMessage)
  | ({ kind: 'response' } & RpcAnswer)
  | ({ kind: 'response.part' } & RpcAnswerPart)
  | {
      kind: 'extension.event'
      extensionId: string
      spaceId?: string
      name: string
      payload: unknown
    }
  | { kind: 'protocol.error'; message: string }
  | { kind: 'pane.save' }
  | { kind: 'shell.pressed' }
  | { kind: 'theme'; tokens: ThemeTokens }
  | { kind: 'breakpoints'; cleared: Breakpoint[] }
  | { kind: 'chat.zoom'; percent: number }
  | { kind: 'settings'; version: number; values: SettingValues }
  | { kind: 'hosts'; hosts: PairedHost[] }
  | { kind: 'chats.held'; chats: string[] }
  | { kind: 'agents.changed' }
  | { kind: 'document.text'; text: string; revision: number }
  | ({ kind: 'files.dropped' } & FileDrop)
  | ({ kind: 'window.header' } & WindowHeader)
  | { kind: 'modal.dismissRequest' }
  | ({ kind: 'panel.context' } & PanelContext)
  | ({ kind: 'panel.contextChange' } & PanelContext)
  | { kind: 'slot.thread-header.chips'; items: SlotChip[] }
  | { kind: 'slot.thread.notices'; items: SlotNotice[] }
  | { kind: 'slot.new-thread.footer'; items: SlotFooter[] }
  | ({ kind: 'slot.new-thread.footer.state' } & SlotFooterState)
  | { kind: 'slot.composer.actions'; items: SlotComposerAction[] }
  | { kind: 'slot.attachment-types'; items: SlotAttachmentType[] }
  | { kind: 'slot.block-renderers'; items: SlotBlockRenderer[] }
  | { kind: 'slot.composer.attach'; typeId: string; blobKey: string }
  | { kind: 'shell.draws'; parts: ShellPart[] }
  | ({ kind: 'surroundings' } & Surroundings)
  | ({ kind: 'visible.height' } & VisibleHeight)
  | { kind: 'sheet.answer'; id: number; answer: WishAnswer }
