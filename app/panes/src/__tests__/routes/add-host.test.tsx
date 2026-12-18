import { render, screen } from '@testing-library/react'
import {
  createMemoryHistory,
  createRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { describe, expect, it, vi } from 'vitest'
import { Route as RootRoute } from '@/routes/__root'
import { Route as AddHostRoute } from '@/routes/add-host'
import { useHostConfigStore } from '@/features/hosts/stores/host-config-store'

vi.mock('@/features/hosts/components/dialog/add-host-screen', () => ({
  AddHostScreen: ({ onCancel }: { onCancel?: () => void }) => (
    <p>{onCancel ? 'cancellable' : 'required'}</p>
  ),
}))

function renderAddHost() {
  const route = createRoute({
    getParentRoute: () => RootRoute,
    path: '/add-host',
    component: AddHostRoute.options.component,
  })
  const router = createRouter({
    routeTree: RootRoute.addChildren([route]),
    history: createMemoryHistory({ initialEntries: ['/add-host'] }),
  })
  return render(<RouterProvider router={router} />)
}

describe('the add-host route', () => {
  it.each([
    [[], 'required'],
    [[{ id: 'h1' }], 'cancellable'],
  ])('with hosts %j shows %s', async (hosts, label) => {
    useHostConfigStore.setState({ hosts } as never)
    renderAddHost()
    expect(await screen.findByText(label)).toBeTruthy()
  })
})
