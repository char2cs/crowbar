import type { ModalHandlers } from './modal-handlers'
import type { LifecycleMessage } from '@/sdk/pane/lifecycle-message'

export interface PageHandlers {
  shown(): Pick<LifecycleMessage, 'paneId' | 'params' | 'state'>
  registered(): void
  keepState(state: unknown): void
  keepTitle(title: string): void
  command(command: string): void
  modal?: ModalHandlers
}
