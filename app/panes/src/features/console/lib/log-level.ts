export const LOG_LEVEL = { debug: 'debug', info: 'info', warn: 'warn', error: 'error' } as const

export type LogLevel = (typeof LOG_LEVEL)[keyof typeof LOG_LEVEL]
