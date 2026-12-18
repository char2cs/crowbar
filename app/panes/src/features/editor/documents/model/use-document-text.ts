import { useMemo, useSyncExternalStore } from 'react'
import type { DocumentRef } from '@/lib/api/document/documents'
import { getEditorHost } from '@/features/editor/host/editor-host'
import { createRafCoalescer } from '@/features/editor/lib/selection/raf-coalescer'
import { documentUri, refFromUri } from '../registry/document-ref'
import { onDocumentOpen } from './document-text'

const RENDER_INTERVAL_MS = 150

const modelText = (uri: string) => getEditorHost()?.documents.get(uri)?.getValue() ?? null

class ShownText {
  private shown: { text: string | null } | null = null

  constructor(private readonly uri: string | null) {}

  readonly read = (): string | null =>
    (this.shown ??= { text: this.uri ? modelText(this.uri) : null }).text

  readonly subscribe = (notify: () => void): (() => void) => {
    const { uri } = this
    const ref = uri ? refFromUri(uri) : null
    if (!uri || !ref) return () => {}
    return new TextSubscription(this, uri, ref, notify).start()
  }

  update(next: string | null): boolean {
    if (next === this.read()) return false
    this.shown = { text: next }
    return true
  }
}

class TextSubscription {
  private content: { dispose(): void } | null = null
  private readonly refresh: ReturnType<typeof createRafCoalescer>

  constructor(
    private readonly text: ShownText,
    private readonly uri: string,
    private readonly ref: DocumentRef,
    private readonly notify: () => void,
  ) {
    this.refresh = createRafCoalescer(() => this.publish(), {
      minIntervalMs: () => RENDER_INTERVAL_MS,
    })
  }

  start(): () => void {
    const stopOpen = onDocumentOpen(this.ref, () => this.follow())
    this.follow()
    return () => {
      stopOpen()
      this.content?.dispose()
      this.refresh.cancel()
    }
  }

  private publish(): void {
    if (this.text.update(modelText(this.uri))) this.notify()
  }

  private follow(): void {
    this.content?.dispose()
    const model = getEditorHost()?.documents.get(this.uri)
    this.content = model?.onDidChangeContent(this.refresh.schedule) ?? null
    if (modelText(this.uri) !== this.text.read()) this.refresh.schedule()
  }
}

export function useDocumentText(ref: DocumentRef | null): string | null {
  const uri = ref ? documentUri(ref) : null
  const text = useMemo(() => new ShownText(uri), [uri])
  return useSyncExternalStore(text.subscribe, text.read)
}
