import { Toast } from '@base-ui/react/toast'

type ToastManager = ReturnType<typeof Toast.createToastManager>
type ToastOptions = Parameters<ToastManager['add']>[0]
const BASE_UI_SUBSCRIBE_KEY = ' subscribe'

type Listener = Parameters<ToastManager[typeof BASE_UI_SUBSCRIBE_KEY]>[0]

class HeldToasts {
  private readonly held = new Map<string, ToastOptions>()
  private readonly heldPromises: (() => void)[] = []
  private listening = 0

  constructor(private readonly manager: ToastManager) {}

  subscribe(listener: Listener): () => void {
    const stop = this.manager[BASE_UI_SUBSCRIBE_KEY](listener)
    this.listening++
    this.held.forEach((options) => this.manager.add(options))
    this.held.clear()
    this.heldPromises.splice(0).forEach((replay) => replay())
    return () => {
      this.listening--
      stop()
    }
  }

  add(options: ToastOptions): string {
    if (this.listening > 0) return this.manager.add(options)
    const id = options.id || crypto.randomUUID()
    this.held.set(id, { ...options, id })
    return id
  }

  close(id?: string) {
    if (id === undefined) this.held.clear()
    if (id !== undefined) this.held.delete(id)
    this.manager.close(id)
  }

  promise: ToastManager['promise'] = (value, options) => {
    if (this.listening > 0) return this.manager.promise(value, options)
    this.heldPromises.push(() => void this.manager.promise(value, options))
    return value
  }

  update: ToastManager['update'] = (id, updates) => {
    const options = this.held.get(id)
    if (options) this.held.set(id, { ...options, ...updates })
    this.manager.update(id, updates)
  }
}

function heldUntilShown(manager: ToastManager): ToastManager {
  const held = new HeldToasts(manager)
  return {
    ...manager,
    [BASE_UI_SUBSCRIBE_KEY]: (listener) => held.subscribe(listener),
    add: (options) => held.add(options),
    close: (id) => held.close(id),
    promise: held.promise,
    update: held.update,
  }
}

export const toastManager: ToastManager = heldUntilShown(Toast.createToastManager())
