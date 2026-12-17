const LEVELS = {
  debug: { rank: 0, method: 'log' },
  info: { rank: 1, method: 'info' },
  warn: { rank: 2, method: 'warn' },
  error: { rank: 3, method: 'error' },
} as const

type LogLevel = keyof typeof LEVELS

interface LoggerConfig {
  enabled: boolean
  minLevel: LogLevel
  prefix: string
}

const DEFAULT_MIN_LEVEL: LogLevel = 'warn'

class EditorLogger {
  private config: LoggerConfig = {
    enabled: import.meta.env.DEV,
    minLevel: DEFAULT_MIN_LEVEL,
    prefix: '[Editor]',
  }

  configure(config: Partial<LoggerConfig>): void {
    this.config = { ...this.config, ...config }
  }

  debug(component: string, message: string, ...args: unknown[]): void {
    this.emit('debug', component, message, args)
  }

  info(component: string, message: string, ...args: unknown[]): void {
    this.emit('info', component, message, args)
  }

  warn(component: string, message: string, ...args: unknown[]): void {
    this.emit('warn', component, message, args)
  }

  error(component: string, message: string, ...args: unknown[]): void {
    this.emit('error', component, message, args)
  }

  metric(message: string): void {
    console[LEVELS.info.method](message)
  }

  private emit(level: LogLevel, component: string, message: string, args: unknown[]): void {
    if (!this.shouldLog(level)) return
    console[LEVELS[level].method](this.formatMessage(component, message), ...args)
  }

  private shouldLog(level: LogLevel): boolean {
    if (!this.config.enabled) return false
    return LEVELS[level].rank >= LEVELS[this.config.minLevel].rank
  }

  private formatMessage(component: string, message: string): string {
    return `${this.config.prefix}${component ? `[${component}]` : ''} ${message}`
  }
}

export const logger = new EditorLogger()
