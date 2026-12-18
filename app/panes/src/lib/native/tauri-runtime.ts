import { convertFileSrc as tauriConvertFileSrc } from '@tauri-apps/api/core'

import { IS_MOBILE } from '@/lib/bridge/platform'

export function isTauri(): boolean {
  return typeof window !== 'undefined' && '__TAURI_INTERNALS__' in window
}

export function isDesktopApp(): boolean {
  return isTauri() && !IS_MOBILE
}

export const convertFileSrc = tauriConvertFileSrc

interface TauriInternals {
  __TAURI_INTERNALS__: {
    invoke: (cmd: string, args?: Record<string, unknown>) => Promise<unknown>
  }
}

export async function tauriInvoke<T = void>(
  cmd: string,
  args?: Record<string, unknown>,
): Promise<T> {
  if (!isTauri()) throw new Error(`tauriInvoke called outside Tauri: ${cmd}`)
  const tauri = window as unknown as TauriInternals
  return (await tauri.__TAURI_INTERNALS__.invoke(cmd, args)) as T
}
