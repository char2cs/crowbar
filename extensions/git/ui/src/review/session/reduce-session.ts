import type { LifecycleMessage } from './lifecycle-message'
import type { DiffLayout } from '@/review/tab/diff-layout'
import type { ReviewView } from '@/review/pane/review-view'
import type { ReviewSession } from './review-session'
import { revealOf } from './reveal-params'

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

function withReveal(session: ReviewSession, { params }: LifecycleMessage): ReviewSession {
  const reveal = revealOf(params)
  if (!reveal || reveal.nonce === session.reveal?.nonce) return session
  return { ...session, view: 'files', reveal }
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
  return withReveal(restored, message)
}

export function reduceSession(session: ReviewSession, message: LifecycleMessage): ReviewSession {
  if (message.event === 'mount') return mounted(session, message)
  if (message.event === 'destroy') return session
  return withReveal({ ...session, active: message.event === 'activate' }, message)
}
