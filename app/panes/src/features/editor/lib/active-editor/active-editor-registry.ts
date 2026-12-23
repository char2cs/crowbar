import type { ActiveEditorContext } from '@/features/editor/lib/active-editor/active-editor-context'

type ActiveEditorListener = (ctx: ActiveEditorContext | undefined) => void

interface PaneState {
  ctx: ActiveEditorContext | undefined
  listeners: Set<ActiveEditorListener>
}

export class ActiveEditorRegistry {
  private readonly panes = new Map<string, PaneState>()

  set(paneId: string, ctx: ActiveEditorContext): void {
    const state = this.stateFor(paneId)
    const unchanged = state.ctx?.uri === ctx.uri && state.ctx?.model === ctx.model
    if (unchanged) return
    this.publish(state, ctx)
  }

  get(paneId: string): ActiveEditorContext | undefined {
    return this.panes.get(paneId)?.ctx
  }

  subscribe(paneId: string, cb: ActiveEditorListener): () => void {
    const state = this.stateFor(paneId)
    state.listeners.add(cb)
    cb(state.ctx)
    return () => state.listeners.delete(cb)
  }

  clear(paneId: string): void {
    const state = this.panes.get(paneId)
    if (!state) return
    this.publish(state, undefined)
  }

  clearIfActive(paneId: string, uri: string): void {
    const state = this.panes.get(paneId)
    if (!state || state.ctx?.uri !== uri) return
    this.publish(state, undefined)
  }

  private stateFor(paneId: string): PaneState {
    const existing = this.panes.get(paneId)
    if (existing) return existing
    const created: PaneState = { ctx: undefined, listeners: new Set() }
    this.panes.set(paneId, created)
    return created
  }

  private publish(state: PaneState, ctx: ActiveEditorContext | undefined): void {
    state.ctx = ctx
    for (const cb of state.listeners) cb(ctx)
  }
}

export const activeEditors = new ActiveEditorRegistry()
