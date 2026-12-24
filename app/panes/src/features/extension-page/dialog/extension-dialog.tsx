import { useEffect, useRef, useState } from 'react'
import { useStore } from 'zustand'
import { XIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { Dialog, DialogPortal, DialogPrimitive } from '@/components/ui/dialog/dialog'
import { DialogBackdrop } from '@/components/ui/primitive-dialog/dialog-backdrop'
import { DialogViewport } from '@/components/ui/primitive-dialog/dialog-viewport'
import { Spinner } from '@/components/ui/spinner/spinner'
import { extensionStore } from '@/core/entities/extension/extension-store'
import type { DialogRequest } from '@/features/extension-page/dialog/dialog-request'
import { useExtensionDialogStore } from '@/features/extension-page/dialog/dialog-store'
import { PageFrame } from '@/features/extension-page/frame/page-frame'
import { usePageOpen } from '@/features/extension-page/use-thread-tabs'
import { usePaneChatWorkspaceId } from '@/features/panes/hooks/view/use-pane-workspace'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { ModalHandlers } from '@/features/extension-page/frame/session/modal-handlers'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { closeRowDialog } from '@/features/window/row-commands/extension-row-command'
import { cn } from '@/lib/styling/class-names'

const BODY_HEIGHT = 256
const WIDTHS: Readonly<Record<string, string>> = {
  small: 'sm:max-w-[440px]',
  medium: 'sm:max-w-[720px]',
  large: 'sm:max-w-[960px]',
  full: 'sm:max-w-none',
}

function useDismissal(close: () => void) {
  const page = useRef<{ ask: (() => void) | null; asked: boolean }>({ ask: null, asked: false })
  const handlesDismiss = (ask: () => void) => {
    page.current.ask = ask
  }
  const dismiss = () => {
    const { ask, asked } = page.current
    if (!ask || asked) return close()
    page.current.asked = true
    ask()
  }
  return { dismiss, handlesDismiss }
}

function useDialogPage({ id, hostId, extensionId, modal }: DialogRequest) {
  const declared = useStore(extensionStore, (s) =>
    Boolean(s.hosts[hostId]?.contributions.some((held) => held.id === extensionId)),
  )
  const [title, setTitle] = useState(modal.title)
  const [busy, setBusy] = useState(false)
  const [height, setHeight] = useState(BODY_HEIGHT)
  const close: ModalHandlers['close'] = (result) => {
    const taken = useExtensionDialogStore.getState().take(id)
    if (taken) closeRowDialog(taken, result)
  }
  const { dismiss, handlesDismiss } = useDismissal(() => close())

  useEffect(() => {
    if (!declared) useExtensionDialogStore.getState().take(id)
  }, [declared, id])

  const handlers: ModalHandlers = {
    close,
    workStarted: () => setBusy(true),
    workFinished: () => setBusy(false),
    title: setTitle,
    fit: setHeight,
    handlesDismiss,
  }
  return { title, busy, height, dismiss, handlers }
}

interface HeaderProps {
  attribution: string
  title: string
  busy: boolean
}

function DialogHeader({ attribution, title, busy }: HeaderProps) {
  return (
    <div className="flex h-11 shrink-0 items-center gap-2 border-b px-4 text-sm">
      <span className="shrink-0 text-muted-foreground">{attribution}</span>
      <DialogPrimitive.Title className="min-w-0 flex-1 truncate font-normal">
        {title}
      </DialogPrimitive.Title>
      {busy && <Spinner aria-label="Working" />}
      <DialogPrimitive.Close
        aria-label="Close"
        render={<Button variant="ghost" size="icon-sm" className="shrink-0" />}
      >
        <XIcon />
      </DialogPrimitive.Close>
    </div>
  )
}

function DialogPage({ dialog, handlers }: { dialog: DialogRequest; handlers: ModalHandlers }) {
  const { hostId, spaceId, extensionId, modal, params } = dialog
  const typeId = `ext.${extensionId}.${modal.id}`
  const paneId = useStore(windowPaneStore, (s) => s.activePaneId)
  const pane = useStore(windowPaneStore, (s) => s.panes[s.activePaneId] ?? null)
  const open = usePageOpen(extensionId, paneId, usePaneChatWorkspaceId(pane) ?? '')
  const owner = {
    extensionId,
    typeId,
    hostId,
    spaceId,
    folderId: dialog.row.folderId,
    threadId: params.thread,
  }
  return (
    <PageFrame
      owner={owner}
      entry={modal.entry}
      paneId={`modal:${extensionId}.${modal.id}`}
      title={modal.title}
      params={params}
      state={null}
      active
      keepState={() => {}}
      keepTitle={handlers.title}
      command={() => {}}
      open={open}
      modal={handlers}
    />
  )
}

function OpenDialog({ dialog }: { dialog: DialogRequest }) {
  const { title, busy, height, dismiss, handlers } = useDialogPage(dialog)
  const host = useHostConfigStore((s) => s.hosts.find((h) => h.id === dialog.hostId)?.name)
  const attribution = `${dialog.extensionName} · ${host ?? LOCAL_HOST.name}`
  const width = WIDTHS[dialog.modal.size] ?? WIDTHS.medium

  return (
    <Dialog open onOpenChange={(open) => !open && dismiss()}>
      <DialogPortal>
        <DialogBackdrop />
        <DialogViewport>
          <DialogPrimitive.Popup
            className={cn(
              'relative row-start-2 flex w-full max-w-[calc(100%-2rem)] flex-col overflow-hidden rounded-xl bg-popover text-popover-foreground shadow-lg/5 outline-none',
              width,
            )}
          >
            <DialogHeader attribution={attribution} title={title} busy={busy} />
            <div className="max-h-[calc(100dvh-8rem)]" style={{ height }}>
              <DialogPage dialog={dialog} handlers={handlers} />
            </div>
          </DialogPrimitive.Popup>
        </DialogViewport>
      </DialogPortal>
    </Dialog>
  )
}

export function ExtensionDialog() {
  const dialog = useExtensionDialogStore((s) => s.dialog)
  return dialog ? <OpenDialog key={dialog.id} dialog={dialog} /> : null
}
