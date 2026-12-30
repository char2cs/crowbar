import { page } from '../../page-api.js'
import { isFilled, refuse } from '../refusal.js'

export function openRow(folderId: string): Promise<void> {
  if (!isFilled(folderId)) return refuse('openRow takes the id of a row.')
  return page().ask({ kind: 'shell.openRow', folderId })
}
