import { page } from '../../page-api.js'
import { isFilled, refuse } from '../refusal.js'

export function openThread(threadId: string): Promise<void> {
  if (!isFilled(threadId)) return refuse('openThread takes the id of a thread.')
  return page().ask({ kind: 'shell.openThread', threadId })
}
