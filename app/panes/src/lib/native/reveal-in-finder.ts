import { postShellFrame } from '@/sdk/shell/post-shell-frame'
import { isDesktopApp, tauriInvoke } from '@/lib/native/tauri-runtime'

const REVEAL_IN_FINDER_TIMEOUT_MS = 3_000

function rejectAfterTimeout(): { timeout: Promise<never>; cancel: () => void } {
  let timer: ReturnType<typeof setTimeout> | undefined
  const timeout = new Promise<never>((_, reject) => {
    timer = setTimeout(
      () => reject(new Error('reveal_in_finder timed out')),
      REVEAL_IN_FINDER_TIMEOUT_MS,
    )
  })
  return { timeout, cancel: () => clearTimeout(timer) }
}

export async function revealItemInFinder(path: string): Promise<void> {
  if (postShellFrame({ kind: 'shell.reveal', path })) return
  if (!isDesktopApp()) return
  const { timeout, cancel } = rejectAfterTimeout()
  try {
    await Promise.race([tauriInvoke('reveal_in_finder', { path }), timeout])
  } finally {
    cancel()
  }
}
