export const STATUS = {
  idle: 'idle',
  connected: 'connected',
  disconnected: 'disconnected',
  migrating: 'migrating',
} as const

export type ConnectionStatus = (typeof STATUS)[keyof typeof STATUS]
