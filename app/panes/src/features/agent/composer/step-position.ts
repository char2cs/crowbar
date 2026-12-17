export interface StepPosition {
  index: number
  total: number
  onPrev: () => void
  onNext: () => void
  noun: 'request' | 'question'
}
