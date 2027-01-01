import type { PaneParams } from './pane-params.js'
import type { OpenTarget } from '../payload/open-target.js'
import type { ModalResult } from '../dialog/modal-result.js'
import type { WishFrame } from '../wish/wish-frame.js'
import type { PaneToast } from '../toast/pane-toast.js'

export type PaneFrame =
  | { kind: 'pane.register'; typeId: string; sdkVersion: string }
  | ({ kind: 'pane.open'; typeId: string; params: PaneParams; url?: string } & Partial<OpenTarget>)
  | { kind: 'pane.setTitle'; title: string }
  | { kind: 'pane.setParams'; params: PaneParams }
  | { kind: 'pane.setState'; state: unknown }
  | { kind: 'pane.setDirty'; dirty: boolean }
  | { kind: 'pane.setHeight'; height: number }
  | { kind: 'pane.setDock'; height: number }
  | { kind: 'pane.openRefused'; title?: string; message: string }
  | { kind: 'request'; id: number; method: string; params: unknown }
  | { kind: 'subscribe'; id: number; event: string }
  | { kind: 'unsubscribe'; id: number }
  | { kind: 'command.run'; command: string }
  | { kind: 'shell.openExternal'; url: string }
  | { kind: 'shell.reveal'; path: string }
  | { kind: 'settings.set'; version: number; key: string; value: unknown }
  | { kind: 'document.edit'; text: string; revision: number }
  | { kind: 'document.showSource' }
  | { kind: 'document.save' }
  | ({ kind: 'shell.toast' } & PaneToast)
  | { kind: 'shell.toastClose'; key: string }
  | { kind: 'modal.close'; result?: ModalResult }
  | { kind: 'modal.setBusy'; busy: boolean }
  | { kind: 'modal.setTitle'; title: string }
  | { kind: 'modal.onDismissRequest' }
  | { kind: 'modal.dismissAnswer'; close: boolean }
  | { kind: 'visible.height.follow' }
  | { kind: 'panel.context' }
  | {
      kind: 'slot.action'
      extensionId: string
      action: string
      params: Record<string, string>
    }
  | { kind: 'slot.new-thread.footer.retry' }
  | { kind: 'window.move' }
  | { kind: 'window.close' }
  | WishFrame
