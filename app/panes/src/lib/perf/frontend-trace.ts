type TraceLevel = 'debug' | 'info' | 'warn' | 'error'

function shortPath(value: string) {
  const normalized = value.replace(/[\\/]+$/, '')
  const parts = normalized.split(/[\\/]/)
  return parts[parts.length - 1] || value
}

function sanitizeEntry([key, value]: [string, unknown]) {
  const isPathString = typeof value === 'string' && /path/i.test(key)
  return isPathString ? [key, shortPath(value)] : [key, value]
}

function sanitizePayload(payload?: Record<string, unknown>) {
  if (!payload) return null
  return Object.fromEntries(Object.entries(payload).map(sanitizeEntry))
}

export function frontendTrace(
  _level: TraceLevel,
  _scope: string,
  _message: string,
  payload?: Record<string, unknown>,
) {
  void sanitizePayload(payload)
}
