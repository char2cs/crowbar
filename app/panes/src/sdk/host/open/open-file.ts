import { page } from '../../page-api.js'
import { isFilled, refuse } from '../refusal.js'

const REFUSED = "openFile takes a path below the Space's root, such as src/main.go."

function isBelowRoot(path: unknown): boolean {
  if (!isFilled(path) || path.startsWith('/')) return false
  return !path.split('/').includes('..')
}

export function openFile(path: string): Promise<void> {
  if (!isBelowRoot(path)) return refuse(REFUSED)
  return page().ask({ kind: 'shell.openFile', path })
}
