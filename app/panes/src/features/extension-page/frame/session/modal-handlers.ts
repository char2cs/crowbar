import type { ModalResult } from '@/sdk/dialog/modal-result'

export interface ModalHandlers {
  close(result?: ModalResult): void
  workStarted(): void
  workFinished(): void
  title(title: string): void
  fit(height: number): void
  handlesDismiss(ask: () => void): void
}

type Incoming = Readonly<Record<string, unknown>>
type Serve = (frame: Incoming) => string | undefined

interface Dialog {
  modal: ModalHandlers
  ask: () => void
  unreadable: string
}

type Handle = (dialog: Dialog, frame: Incoming) => string | undefined

const CONSENTS: readonly unknown[] = [undefined, 'keep-work-at-risk', 'discard-work-at-risk']

function resultOf(result: unknown): ModalResult | null {
  const isObject = typeof result === 'object' && result !== null && !Array.isArray(result)
  if (!isObject) return null
  const held = result as ModalResult
  const known = CONSENTS.includes(held.consent) && CONSENTS.includes(held['resume-consent'])
  return known ? held : null
}

function close({ modal, unreadable }: Dialog, { result }: Incoming): string | undefined {
  const held = result === undefined ? undefined : resultOf(result)
  if (held === null) return unreadable
  modal.close(held)
  return undefined
}

function setBusy({ modal, unreadable }: Dialog, { busy }: Incoming): string | undefined {
  if (typeof busy !== 'boolean') return unreadable
  const report = busy ? modal.workStarted : modal.workFinished
  report()
  return undefined
}

function setTitle({ modal, unreadable }: Dialog, { title }: Incoming): string | undefined {
  if (typeof title !== 'string') return unreadable
  modal.title(title)
  return undefined
}

function onDismissRequest({ modal, ask }: Dialog): undefined {
  modal.handlesDismiss(ask)
}

function dismissAnswer(
  { modal, unreadable }: Dialog,
  { close: agreed }: Incoming,
): string | undefined {
  if (typeof agreed !== 'boolean') return unreadable
  if (agreed) modal.close()
  return undefined
}

function setHeight({ modal, unreadable }: Dialog, { height }: Incoming): string | undefined {
  if (typeof height !== 'number') return unreadable
  modal.fit(height)
  return undefined
}

const HANDLES: Readonly<Record<string, Handle>> = {
  'modal.close': close,
  'modal.setBusy': setBusy,
  'modal.setTitle': setTitle,
  'modal.onDismissRequest': onDismissRequest,
  'modal.dismissAnswer': dismissAnswer,
  'pane.setHeight': setHeight,
}

export function modalServes(dialog: Dialog): Readonly<Record<string, Serve>> {
  const served = Object.entries(HANDLES).map(
    ([kind, handle]) => [kind, (frame: Incoming) => handle(dialog, frame)] as const,
  )
  return Object.fromEntries(served)
}
