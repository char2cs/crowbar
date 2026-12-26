import { useCallback, useState, type Dispatch, type SetStateAction } from 'react'

async function runGuarded(
  task: () => Promise<unknown>,
  setBusy: Dispatch<SetStateAction<boolean>>,
): Promise<void> {
  setBusy(true)
  try {
    await task()
  } finally {
    setBusy(false)
  }
}

export function useGuardedRun() {
  const [busy, setBusy] = useState(false)
  const run = useCallback(
    (task: () => Promise<unknown>) => (busy ? Promise.resolve() : runGuarded(task, setBusy)),
    [busy],
  )
  return { busy, run }
}
