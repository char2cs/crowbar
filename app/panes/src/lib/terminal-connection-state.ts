export const TerminalConnectionState = {
  Connecting: 'connecting',
  Open: 'open',
  Exited: 'exited',
  Dropped: 'dropped',
  Closed: 'closed',
} as const

export type TerminalConnectionState =
  (typeof TerminalConnectionState)[keyof typeof TerminalConnectionState]
