export type PromptFact =
  | { state: 'pending'; seq: number; launch?: true }
  | { state: 'delivered'; turnId: string }
  | { state: 'settled'; builtin?: true }
  | { state: 'refused'; reason: string }
  | { state: 'retried'; by: string }
  | { state: 'retracted'; turnId?: string }
