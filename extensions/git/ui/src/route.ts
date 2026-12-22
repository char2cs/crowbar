import { page, type PaneClient } from '@crowbar/pane-sdk'
import { createElement, type ReactElement } from 'react'
import { ChangesEntry } from '@/changes/changes-entry'
import { DiscardModal } from '@/discard/discard-modal'
import { RemoveRepoModal } from '@/removerepo/remove-repo-modal'
import { ReviewEntry } from '@/review/review-entry'
import { RegisteredPage, type RegisteredPageProps } from './registered-page'

const ROUTES = ['changes', 'review', 'discard', 'remove-repo'] as const

type Route = (typeof ROUTES)[number]

const DEFAULT_ROUTE: Route = 'changes'

export function routeFromHash(hash: string): Route {
  const name = hash.replace(/^#/, '')
  return isRoute(name) ? name : DEFAULT_ROUTE
}

export function pageFromHash(hash: string): ReactElement<RegisteredPageProps> {
  const route = routeFromHash(hash)
  const client = page()
  const awaitsMount = route === 'discard' || route === 'remove-repo'
  return createElement(RegisteredPage, { client, awaitsMount, children: contentOf(route, client) })
}

function contentOf(route: Route, client: PaneClient): ReactElement {
  if (route === 'discard') return createElement(DiscardModal)
  if (route === 'remove-repo') return createElement(RemoveRepoModal)
  if (route === 'review') return createElement(ReviewEntry, { client })
  return createElement(ChangesEntry, { client })
}

function isRoute(name: string): name is Route {
  return (ROUTES as readonly string[]).includes(name)
}
