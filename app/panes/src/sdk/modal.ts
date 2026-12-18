import type { ModalBusy } from './dialog/modal-busy'
import type { ModalConsent } from './dialog/modal-consent'
import type { ModalResult } from './dialog/modal-result'
import { page } from './page-api'
import type { PaneParams } from './pane/pane-params'

const RESULT_KEYS = ['value', 'then', 'consent', 'resume-consent']
const CONSENTS: readonly ModalConsent[] = ['keep-work-at-risk', 'discard-work-at-risk']

function isPlainObject(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

function validConsent(value: unknown): boolean {
  return value === undefined || CONSENTS.includes(value as ModalConsent)
}

function checkedResult(result: unknown): ModalResult {
  if (!isPlainObject(result)) throw new TypeError('modal.close: the result must be an object')
  const unknown = Object.keys(result).find((key) => !RESULT_KEYS.includes(key))
  if (unknown) throw new TypeError(`modal.close: unknown result field ${unknown}`)
  if (!validConsent(result.consent) || !validConsent(result['resume-consent'])) {
    throw new TypeError('modal.close: consent must be keep-work-at-risk or discard-work-at-risk')
  }
  return result
}

export const modal = {
  params(): PaneParams {
    return page().params()
  },
  close(result?: ModalResult): void {
    page().closeModal(result === undefined ? undefined : checkedResult(result))
  },
  onDismissRequest(handler: () => boolean | Promise<boolean>): void {
    page().onDismissRequest(handler)
  },
  setBusy(busy: ModalBusy): void {
    page().setModalBusy(busy)
  },
  setTitle(title: string): void {
    page().setModalTitle(title)
  },
}
