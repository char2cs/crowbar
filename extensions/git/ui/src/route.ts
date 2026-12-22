import { page } from '@crowbar/pane-sdk'
import { createElement, type ReactElement } from 'react'
import { ChangesEntry } from '@/changes/entry/changes-entry'
import { DiscardModal } from '@/discard/discard-modal'
import { RemoveRepoModal } from '@/removerepo/remove-repo-modal'
import { ReviewEntry } from '@/review/entry/review-entry'

const ROUTES = ['changes', 'review', 'discard', 'remove-repo'] as const

type Route = (typeof ROUTES)[number]

const DEFAULT_ROUTE: Route = 'changes'

export function routeFromHash(hash: string): Route {
  const name = hash.replace(/^#/, '')
  return isRoute(name) ? name : DEFAULT_ROUTE
}

export function pageFromHash(hash: string): ReactElement {
  const route = routeFromHash(hash)
  if (route === 'discard') return createElement(DiscardModal)
  if (route === 'remove-repo') return createElement(RemoveRepoModal)
  if (route === 'review') return createElement(ReviewEntry, { client: page() })
  return createElement(ChangesEntry, { client: page() })
}

function isRoute(name: string): name is Route {
  return (ROUTES as readonly string[]).includes(name)
}
