const DEFAULT_IDLE_TIMEOUT_MS = 200

interface IdleTaskHandle {
  cancel: () => void
}

function guarded(task: () => void, isCancelled: () => boolean): () => void {
  return () => {
    if (!isCancelled()) task()
  }
}

function cancellable(release: () => void): { handle: IdleTaskHandle; isCancelled: () => boolean } {
  let cancelled = false
  const handle = {
    cancel: () => {
      if (cancelled) return
      cancelled = true
      release()
    },
  }
  return { handle, isCancelled: () => cancelled }
}

export function scheduleIdleTask(
  task: () => void,
  options: { timeout?: number } = {},
): IdleTaskHandle {
  const timeout = options.timeout ?? DEFAULT_IDLE_TIMEOUT_MS
  let release = (): void => {}
  const { handle, isCancelled } = cancellable(() => release())
  const run = guarded(task, isCancelled)

  if (typeof requestIdleCallback === 'function') {
    const id = requestIdleCallback(run, { timeout })
    release = () => cancelIdleCallback(id)
    return handle
  }

  const id = setTimeout(run, 0)
  release = () => clearTimeout(id)
  return handle
}
