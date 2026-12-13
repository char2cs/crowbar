export interface ModalResult {
  value?: unknown
  then?: unknown
  consent?: 'discard-work-at-risk'
  'resume-consent'?: 'keep-work-at-risk' | 'discard-work-at-risk'
}
