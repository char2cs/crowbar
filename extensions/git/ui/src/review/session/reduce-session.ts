import type { LifecycleMessage } from './lifecycle-message'
import type { DiffLayout } from '@/review/tab/diff-layout'
import type { ReviewView } from '@/review/pane/review-view'
import type { ReviewSession } from './review-session'
import { revealedPath } from './reveal-params'

const THREAD_PARAM = 'threadId'

const VIEWS: readonly ReviewView[] = ['conversation', 'files']

const LAYOUTS: readonly DiffLayout[] = ['split', 'unified']

export const INITIAL_SESSION: ReviewSession = {
  wsId: null,
  view: 'conversation',
  diffStyle: 'split',
  active: true,
}

interface SavedState {
  view?: ReviewView
  diffStyle?: DiffLayout
}

function savedOf(state: unknown): SavedState {
  if (!(state instanceof Object)) return {}
  const view: unknown = Reflect.get(state, 'view')
  const diffStyle: unknown = Reflect.get(state, 'diffStyle')
  return {
    view: VIEWS.find((candidate) => candidate === view),
    diffStyle: LAYOUTS.find((candidate) => candidate === diffStyle),
  }
}

function withReveal(session: ReviewSession, path: string | undefined): ReviewSession {
  if (!path) return session
  const nonce = (session.reveal?.nonce ?? 0) + 1
  return { ...session, view: 'files', reveal: { path, nonce } }
}

function mounted(session: ReviewSession, message: LifecycleMessage): ReviewSession {
  const saved = savedOf(message.state)
  const restored: ReviewSession = {
    ...session,
    wsId: message.params[THREAD_PARAM] ?? session.wsId,
    view: saved.view ?? session.view,
    diffStyle: saved.diffStyle ?? session.diffStyle,
    active: true,
  }
  return withReveal(restored, revealedPath(message.params))
}

export function reduceSession(session: ReviewSession, message: LifecycleMessage): ReviewSession {
  if (message.event === 'mount') return mounted(session, message)
  if (message.event === 'activate') {
    return withReveal({ ...session, active: true }, revealedPath(message.params))
  }
  if (message.event === 'deactivate' || message.event === 'park') {
    return { ...session, active: false }
  }
  return session
}
