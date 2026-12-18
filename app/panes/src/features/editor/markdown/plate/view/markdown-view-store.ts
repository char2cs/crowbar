import { create } from 'zustand'
import {
  RICH_VIEW,
  SOURCE_VIEW,
  type MarkdownView,
} from '@/features/editor/markdown/plate/view/markdown-view'

type Views = Record<string, MarkdownView>

interface MarkdownViewState {
  views: Views
  setView: (bufferId: string, view: MarkdownView) => void
  toggleView: (bufferId: string) => void
  clearView: (bufferId: string) => void
}

function withView(views: Views, bufferId: string, view: MarkdownView): Views {
  return { ...views, [bufferId]: view }
}

function flipped(view: MarkdownView): MarkdownView {
  return view === RICH_VIEW ? SOURCE_VIEW : RICH_VIEW
}

function withoutView(
  state: MarkdownViewState,
  bufferId: string,
): MarkdownViewState | Partial<MarkdownViewState> {
  if (!(bufferId in state.views)) return state
  const next = { ...state.views }
  delete next[bufferId]
  return { views: next }
}

export const useMarkdownViewStore = create<MarkdownViewState>((set) => ({
  views: {},
  setView: (bufferId, view) => set((s) => ({ views: withView(s.views, bufferId, view) })),
  toggleView: (bufferId) =>
    set((s) => ({
      views: withView(s.views, bufferId, flipped(s.views[bufferId] ?? RICH_VIEW)),
    })),
  clearView: (bufferId) => set((s) => withoutView(s, bufferId)),
}))

export const selectMarkdownView =
  (bufferId: string) =>
  (state: MarkdownViewState): MarkdownView =>
    state.views[bufferId] ?? RICH_VIEW
