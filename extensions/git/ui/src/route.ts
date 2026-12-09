const ROUTES = ['changes', 'review', 'discard', 'remove-repo'] as const

type Route = (typeof ROUTES)[number]

const DEFAULT_ROUTE: Route = 'changes'

export function routeFromHash(hash: string): Route {
  const name = hash.replace(/^#/, '')
  return isRoute(name) ? name : DEFAULT_ROUTE
}

function isRoute(name: string): name is Route {
  return (ROUTES as readonly string[]).includes(name)
}
