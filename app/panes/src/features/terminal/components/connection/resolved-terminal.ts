export type ResolvedTerminal =
  { sessionId: string; created: boolean } | { gone: true } | { unknown: true }
