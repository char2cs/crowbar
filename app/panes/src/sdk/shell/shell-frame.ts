import type { Breakpoint } from '../layout/breakpoint'
import type { FileDrop } from '../payload/file-drop'
import type { LifecycleMessage } from '../pane/lifecycle-message'
import type { PairedHost } from '../payload/paired-host'
import type { PanelContext } from '../payload/panel-context'
import type { RpcFailure } from '../payload/rpc-failure'
import type { SettingValues } from '../payload/setting-values'
import type { SlotAttachmentType } from '../slot/composer/slot-attachment-type'
import type { SlotBlockRenderer } from '../slot/feed/slot-block-renderer'
import type { SlotChip } from '../slot/composer/slot-chip'
import type { SlotComposerAction } from '../slot/composer/slot-composer-action'
import type { SlotFooter } from '../slot/footer/slot-footer'
import type { SlotFooterState } from '../slot/footer/slot-footer-state'
import type { SlotNotice } from '../slot/footer/slot-notice'
import type { ThemeTokens } from '../theme/theme-tokens'

export type ShellFrame =
  | ({ kind: 'lifecycle' } & LifecycleMessage)
  | { kind: 'response'; id: number; result?: unknown; error?: RpcFailure }
  | {
      kind: 'extension.event'
      extensionId: string
      spaceId?: string
      name: string
      payload: unknown
    }
  | { kind: 'protocol.error'; message: string }
  | { kind: 'pane.save' }
  | { kind: 'theme'; tokens: ThemeTokens }
  | { kind: 'breakpoints'; cleared: Breakpoint[] }
  | { kind: 'chat.zoom'; percent: number }
  | { kind: 'settings'; version: number; values: SettingValues }
  | { kind: 'hosts'; hosts: PairedHost[] }
  | { kind: 'agents.changed' }
  | { kind: 'document.text'; text: string }
  | ({ kind: 'files.dropped' } & FileDrop)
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
