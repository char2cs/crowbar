import type { ModalResult } from '@/sdk/dialog/modal-result'
import type { LifecycleMessage } from '@/sdk/pane/lifecycle-message'

export interface ModalHandlers {
  close(result?: ModalResult): void
  busy(busy: boolean): void
  title(title: string): void
  fit(height: number): void
  handlesDismiss(ask: () => void): void
}

export interface PageHandlers {
  shown(): Pick<LifecycleMessage, 'paneId' | 'params' | 'state'>
  registered(): void
  keepState(state: unknown): void
  keepTitle(title: string): void
  command(command: string): void
  modal?: ModalHandlers
}
