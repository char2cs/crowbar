import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { screen } from '@testing-library/react'
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
} from '@tanstack/react-router'
import { startApp } from '@/app-root'

const boot = vi.hoisted(() => ({ hydrate: vi.fn<() => Promise<void>>() }))
const reporting = vi.hoisted(() => ({ report: vi.fn() }))
vi.mock('@/features/window/lib/boot', () => ({ hydrateCriticalStores: boot.hydrate }))
vi.mock('@/lib/errors/report', () => reporting)

function pageRouter() {
  const rootRoute = createRootRoute()
  const indexRoute = createRoute({
    getParentRoute: () => rootRoute,
    path: '/',
    component: () => <p>app page</p>,
  })
  return createRouter({
    routeTree: rootRoute.addChildren([indexRoute]),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  })
}

describe('app root', () => {
  beforeEach(() => {
    document.body.innerHTML = '<div id="root"></div>'
  })

  afterEach(() => {
    document.body.innerHTML = ''
    vi.clearAllMocks()
  })

  it('refuses to mount when the page has no root element', async () => {
    boot.hydrate.mockResolvedValue()
    document.body.innerHTML = ''
    await expect(startApp(pageRouter())).rejects.toThrow('#root is missing from the page')
  })

  it('mounts after the critical stores hydrate', async () => {
    boot.hydrate.mockResolvedValue()
    await startApp(pageRouter())
    expect(await screen.findByText('app page')).toBeInTheDocument()
    expect(reporting.report).not.toHaveBeenCalled()
  })

  it('reports a failed restore and still mounts the app', async () => {
    const failure = new Error('layout unreadable')
    boot.hydrate.mockRejectedValue(failure)
    await startApp(pageRouter())
    expect(reporting.report).toHaveBeenCalledWith(failure, { action: 'Restore the last session' })
    expect(await screen.findByText('app page')).toBeInTheDocument()
  })
})
