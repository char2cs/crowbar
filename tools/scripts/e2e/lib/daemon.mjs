import { until } from './wait.mjs'

const BASE = 'http://crowbar.local'

export function daemonClient(socket, access = {}) {
  async function call(method, path, body, headers) {
    const tcp = socket.startsWith('http')
    const res = await fetch((tcp ? socket : BASE) + path, {
      method,
      ...(tcp ? {} : { unix: socket }),
      ...(access.tls ? { tls: access.tls } : {}),
      headers: {
        ...(body === undefined ? {} : { 'content-type': 'application/json' }),
        ...access.headers,
        ...headers,
      },
      body: body === undefined ? undefined : JSON.stringify(body),
    })
    const text = await res.text()
    let json = null
    try {
      json = text ? JSON.parse(text) : null
    } catch {
    }
    return { status: res.status, ok: res.ok, json, text }
  }
  async function data(method, path, body) {
    const res = await call(method, path, body)
    if (!res.ok) throw new Error(`${method} ${path} -> ${res.status}: ${res.text.slice(0, 300)}`)
    return res.json?.data
  }
  return {
    socket,
    call,
    get: (path) => data('GET', path),
    post: (path, body) => data('POST', path, body ?? {}),
    put: (path, body) => data('PUT', path, body),
    remove: (path) => data('DELETE', path),
    async health() {
      try {
        const res = await call('GET', '/v1/health')
        return res.ok ? res.json : null
      } catch {
        return null
      }
    },
    waitHealthy(timeout = 60_000) {
      return until(
        'the daemon to report ok on /v1/health',
        async () => {
          const health = await this.health()
          return health?.data?.status === 'ok' ? health : null
        },
        { timeout },
      )
    },
  }
}
