import type { ModalConsent } from './modal-consent.js'

export interface ModalResult {
  value?: unknown
  then?: unknown
  consent?: ModalConsent
  'resume-consent'?: ModalConsent
}
