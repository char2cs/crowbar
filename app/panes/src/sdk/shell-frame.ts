import type { Breakpoint } from './breakpoint'
import type { FileDrop } from './file-drop'
import type { LifecycleMessage } from './lifecycle-message'
import type { PairedHost } from './paired-host'
import type { PanelContext } from './panel-context'
import type { RpcFailure } from './rpc-failure'
import type { SettingValues } from './setting-values'
import type { SlotAttachmentType } from './slot-attachment-type'
import type { SlotBlockRenderer } from './slot-block-renderer'
import type { SlotChip } from './slot-chip'
import type { SlotComposerAction } from './slot-composer-action'
import type { SlotFooter } from './slot-footer'
import type { SlotFooterState } from './slot-footer-state'
import type { SlotNotice } from './slot-notice'
import type { ThemeTokens } from './theme-tokens'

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
