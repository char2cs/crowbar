import { page } from '../../page-api.js'

export function openSettings(): Promise<void> {
  return page().ask({ kind: 'shell.openSettings' })
}
