export const LOG_STATE = {
  idle: 'idle',
  connecting: 'connecting',
  live: 'live',
  reconnecting: 'reconnecting',
} as const

export type LogStreamState = (typeof LOG_STATE)[keyof typeof LOG_STATE]
