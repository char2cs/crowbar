import { createStore } from 'zustand'
import type { PaneClient } from '@/sdk/pane/pane-client'

export interface DocumentSession {
  text: string | null
  revision: number
}

export const documentSession = createStore<DocumentSession>()(() => ({ text: null, revision: 0 }))

export function followDocumentText(client: Pick<PaneClient, 'onDocumentText' | 'onLifecycle'>) {
  client.onDocumentText((text, revision) => documentSession.setState({ text, revision }))
  client.onLifecycle(({ event }) => {
    if (event === 'park' || event === 'destroy') documentSession.setState({ text: null })
  })
}
