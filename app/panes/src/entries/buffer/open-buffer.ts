import type { DocumentUnavailable } from '@/features/panes/types/editor/document-unavailable'

export interface OpenBuffer {
  (wsId: string, saved: unknown, refuse: { (reason: DocumentUnavailable): void }): Promise<unknown>
}
