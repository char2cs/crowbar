import type { DocumentRegistry } from '@/features/editor/documents/registry/document-registry'
import type { EditorManager } from '@/features/editor/lib/pane/editor-manager'

export interface EditorHost {
  readonly manager: EditorManager
  readonly documents: DocumentRegistry
  readonly languageOf: (uri: string) => string
}

type EditorHostBuild = (released: (uri: string) => void) => Promise<EditorHost>

class EditorHostState {
  private host: EditorHost | null = null
  private loading: Promise<EditorHost> | null = null
  private build: EditorHostBuild | null = null
  private readonly listeners = new Set<() => void>()
  private readonly heldWith = new Map<string, (() => void)[]>()

  current(): EditorHost | null {
    return this.host
  }

  subscribe(listener: () => void): () => void {
    this.listeners.add(listener)
    return () => {
      this.listeners.delete(listener)
    }
  }

  releaseWithDocument(uri: string, dispose: () => void): void {
    if (!this.host?.documents.has(uri)) return dispose()
    this.heldWith.set(uri, [...(this.heldWith.get(uri) ?? []), dispose])
  }

  reopenDocument(uri: string, reopen: () => void): void {
    const kept = this.heldWith.get(uri) ?? []
    this.heldWith.delete(uri)
    try {
      this.host?.documents.release(uri)
      reopen()
    } finally {
      for (const dispose of kept) this.releaseWithDocument(uri, dispose)
    }
  }

  installBuild(next: EditorHostBuild): void {
    this.build = next
  }

  load(): Promise<EditorHost> {
    if (!this.build) return Promise.reject(new Error('This page has no code editor'))
    this.loading ??= this.build(this.released).then(
      (built) => this.adopt(built),
      (err: unknown) => this.failLoading(err),
    )
    return this.loading
  }

  private adopt(built: EditorHost): EditorHost {
    this.host = built
    for (const listener of [...this.listeners]) listener()
    return built
  }

  private failLoading(err: unknown): never {
    this.loading = null
    throw err
  }

  private readonly released = (uri: string): void => {
    const held = this.heldWith.get(uri) ?? []
    this.heldWith.delete(uri)
    for (const dispose of held) dispose()
  }
}

const state = new EditorHostState()

export function getEditorHost(): EditorHost | null {
  return state.current()
}

export function subscribeEditorHost(listener: () => void): () => void {
  return state.subscribe(listener)
}

export function releaseWithDocument(uri: string, dispose: () => void): void {
  state.releaseWithDocument(uri, dispose)
}

export function reopenDocument(uri: string, reopen: () => void): void {
  state.reopenDocument(uri, reopen)
}

export function installEditorHostBuild(next: EditorHostBuild): void {
  state.installBuild(next)
}

export function loadEditorHost(): Promise<EditorHost> {
  return state.load()
}
