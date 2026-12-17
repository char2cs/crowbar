import './types'

type Bridge = Window['__CROWBAR__']
type Handler = (payload: unknown) => void

class BridgeListeners {
  private readonly byEvent = new Map<string, Set<Handler>>()

  on: Bridge['on'] = (event, handler) => {
    const known = this.byEvent.get(event) ?? new Set<Handler>()
    known.add(handler as Handler)
    this.byEvent.set(event, known)
    return () => void known.delete(handler as Handler)
  }

  emit: Bridge['emit'] = (event, payload) => {
    this.byEvent.get(event)?.forEach((handler) => handler(payload))
  }
}

function installBridge(): void {
  const existing = (window.__CROWBAR__ ?? {}) as Partial<Bridge>
  const listeners = new BridgeListeners()
  const polyfilled: Bridge = {
    mode: existing.mode ?? 'local',
    endpoint: existing.endpoint ?? import.meta.env.VITE_API_URL ?? 'http://localhost:7457',
    on: existing.on ?? listeners.on,
    emit: existing.emit ?? listeners.emit,
  }
  Object.assign(window, { __CROWBAR__: Object.assign(existing, polyfilled) })
}

if (typeof window !== 'undefined') installBridge()
