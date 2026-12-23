import type { ModalHandlers } from './page-handlers'
import type { ModalResult } from '@/sdk/dialog/modal-result'

type Incoming = Readonly<Record<string, unknown>>
type Serve = (frame: Incoming) => string | undefined

const CONSENTS: readonly unknown[] = [undefined, 'keep-work-at-risk', 'discard-work-at-risk']

function resultOf(result: unknown): ModalResult | null {
  if (typeof result !== 'object' || result === null || Array.isArray(result)) return null
  const held = result as ModalResult
  const known = CONSENTS.includes(held.consent) && CONSENTS.includes(held['resume-consent'])
  return known ? held : null
}

export function modalServes(
  modal: ModalHandlers,
  dismissRequest: () => void,
  unreadable: string,
): Readonly<Record<string, Serve>> {
  return {
    'modal.close': ({ result }) => {
      if (result === undefined) return void modal.close()
      const held = resultOf(result)
      if (!held) return unreadable
      modal.close(held)
    },
    'modal.setBusy': ({ busy }) => {
      if (typeof busy !== 'boolean') return unreadable
      modal.busy(busy)
    },
    'modal.setTitle': ({ title }) => {
      if (typeof title !== 'string') return unreadable
      modal.title(title)
    },
    'modal.onDismissRequest': () => {
      modal.handlesDismiss(dismissRequest)
      return undefined
    },
    'modal.dismissAnswer': ({ close }) => {
      if (typeof close !== 'boolean') return unreadable
      if (close) modal.close()
    },
    'pane.setHeight': ({ height }) => {
      if (typeof height !== 'number') return unreadable
      modal.fit(height)
    },
  }
}
