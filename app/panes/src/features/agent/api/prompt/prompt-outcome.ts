export interface PromptOutcome {
  state: 'waiting' | 'pending' | 'delivered' | 'consumed' | 'retracted' | 'failed' | 'unknown'
  takeBack?: string
}
