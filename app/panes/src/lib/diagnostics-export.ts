import { UserFacingError } from '@/lib/errors/user-facing-error'
import { isDesktopApp, tauriInvoke } from '@/lib/tauri-runtime'

export async function exportDiagnostics(): Promise<string> {
  if (!isDesktopApp()) throw new UserFacingError('Diagnostics export requires the desktop app')
  return tauriInvoke<string>('diagnostics_export')
}
