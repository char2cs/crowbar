import { createElement, type ReactElement } from 'react'
import { DiscardModal } from '@/discard/discard-modal'
import { RemoveRepoModal } from '@/removerepo/remove-repo-modal'

const ROUTES = ['changes', 'review', 'discard', 'remove-repo'] as const

type Route = (typeof ROUTES)[number]

const DEFAULT_ROUTE: Route = 'changes'

export function routeFromHash(hash: string): Route {
  const name = hash.replace(/^#/, '')
  return isRoute(name) ? name : DEFAULT_ROUTE
}

export function pageFromHash(hash: string): ReactElement | null {
  const route = routeFromHash(hash)
  if (route === 'discard') return createElement(DiscardModal)
  if (route === 'remove-repo') return createElement(RemoveRepoModal)
  return null
}

function isRoute(name: string): name is Route {
  return (ROUTES as readonly string[]).includes(name)
}
