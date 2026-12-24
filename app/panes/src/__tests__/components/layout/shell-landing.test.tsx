import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { act, render, screen } from '@testing-library/react'
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  RouterProvider,
  useParams,
} from '@tanstack/react-router'
import { ShellLanding } from '@/components/layout/shell-landing'
import { useProjectStore } from '@/core/entities/selection/active-project'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import {
  markProjectsSynced,
  projectDTO,
  seedProjects,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { seedChatPaneRecord } from '@/__tests__/__fixtures__/panes/view-state'

const install = vi.hoisted(() => ({ localDaemon: true }))

vi.mock('@/features/hosts/lib/transport/local-daemon', () => ({
  hasLocalDaemon: () => install.localDaemon,
}))

vi.mock('@/features/hosts/lib/placement/host-resolve-cached', () => ({
  isChatRecalled: (chatId: string) => chatId === 'c-recalled',
}))

function ProjectHome() {
  const { spaceId: projectId } = useParams({ strict: false })
  return <p>project home {projectId}</p>
}

function renderLanding() {
  const root = createRootRoute()
  const landing = createRoute({ getParentRoute: () => root, path: '/', component: ShellLanding })
  const home = createRoute({
    getParentRoute: () => root,
    path: '/ide/$spaceId',
    component: ProjectHome,
  })
  const addHost = createRoute({
    getParentRoute: () => root,
    path: '/add-host',
    component: () => <p>add a host</p>,
  })
  const router = createRouter({
    routeTree: root.addChildren([landing, home, addHost]),
    history: createMemoryHistory({ initialEntries: ['/'] }),
  })
  return render(<RouterProvider router={router} />)
}

beforeEach(() => {
  install.localDaemon = true
  resetHostWorld()
  useProjectStore.setState({ activeProjectId: '' })
})

afterEach(() => resetHostWorld())

describe('the landing', () => {
  it('with no Space and no host, says to add the first space', async () => {
    markProjectsSynced()
    renderLanding()
    expect(await screen.findByRole('heading', { name: 'Add your first space' })).toBeTruthy()
    expect(screen.getByText('A space is the place where your repositories live.')).toBeTruthy()
    expect(screen.queryByText('add a host')).toBeNull()
  })

  it('does not ask for a Space before the local daemon has listed its own', async () => {
    renderLanding()
    expect(await screen.findByText(/waiting for your hosts/i)).toBeTruthy()
    expect(screen.queryByText('Add your first space')).toBeNull()

    act(() => markProjectsSynced())

    expect(await screen.findByText('Add your first space')).toBeTruthy()
  })

  it('enters the Space the local daemon lists once it is heard from', async () => {
    renderLanding()
    expect(await screen.findByText(/waiting for your hosts/i)).toBeTruthy()

    act(() => seedProjects([projectDTO({ id: 'proj-1' })]))

    expect(await screen.findByText('project home proj-1')).toBeTruthy()
  })

  it('with no local daemon and no host, asks for one at once', async () => {
    install.localDaemon = false
    renderLanding()
    expect(await screen.findByText('add a host')).toBeTruthy()
  })

  it('waits on the paired hosts, then enters the project the first one lists', async () => {
    pairRemoteHost('host-1', 'Studio')
    renderLanding()
    expect(await screen.findByText(/waiting for your hosts/i)).toBeTruthy()
    expect(screen.queryByText(/project home/)).toBeNull()

    act(() => seedProjects([projectDTO({ id: 'proj-1' })]))

    expect(await screen.findByText('project home proj-1')).toBeTruthy()
  })

  it.each([
    {
      name: 'with no saved selection, enters the project the list draws first',
      projects: [
        projectDTO({ id: 'b-first-made', order: 0 }),
        projectDTO({ id: 'a-later', order: 0 }),
      ],
      saved: '',
      entered: 'a-later',
    },
    {
      name: 'enters the saved project when its host lists it',
      projects: [projectDTO({ id: 'p1', order: 0 }), projectDTO({ id: 'p2', order: 1 })],
      saved: 'p2',
      entered: 'p2',
    },
  ])('$name', async ({ projects, saved, entered }) => {
    pairRemoteHost()
    seedProjects(projects)
    useProjectStore.setState({ activeProjectId: saved })
    renderLanding()
    expect(await screen.findByText(`project home ${entered}`)).toBeTruthy()
  })
})

describe('the landing of a phone with a paired host that has not listed', () => {
  const WAITING = /Waiting for your hosts to list their projects/

  beforeEach(() => {
    pairRemoteHost('h1', 'rig')
    resetWindowPaneStoreForTests()
  })
  afterEach(() => resetWindowPaneStoreForTests())

  it('says it waits for the hosts when no chat is open', async () => {
    renderLanding()
    expect(await screen.findByText(WAITING)).toBeTruthy()
  })

  it('does not stack the waiting panel under a chat recalled from the last run', async () => {
    seedChatPaneRecord(windowPaneStore, 'pane-1', 'c-recalled', null)
    renderLanding()
    await act(async () => {})
    expect(screen.queryByText(WAITING)).toBeNull()
  })
})
