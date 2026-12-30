import { act, fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, it, expect, vi } from 'vitest'
import type { HostedSpace } from '@/core/entities/hosted-space'
import { RowMetricsContext, TOUCH_ROW_METRICS } from '@/components/sidebar/row/row-metrics'
import { SidebarProjectSwitcher } from '@/components/layout/sidebar-panel/sidebar-project-switcher'
import { performRenameProject } from '@/components/sidebar/row/row-actions'
import { destroyHostRuntime, getOrCreateHostRuntime } from '@/features/hosts/host-runtime-registry'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'
import { streamDaemonFor } from '@/__tests__/__fixtures__/daemon/stream-daemon'
import { followSpaces } from '@/core/entities/entity/follow-spaces'
import { projectDTO } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { selectSpaces, useSelect } from '@/core/entities/selection/select'
import { useHostConfigStore } from '@/features/hosts/host-config-store'

vi.mock('@/components/sidebar/row/row-actions', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/components/sidebar/row/row-actions')>()),
  performRenameProject: vi.fn().mockResolvedValue(undefined),
}))

const { apiFetch } = vi.hoisted(() => ({ apiFetch: vi.fn() }))
vi.mock('@/lib/api/fetch', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/fetch')>()),
  apiFetch,
}))

beforeEach(() => {
  vi.clearAllMocks()
  apiFetch.mockResolvedValue(undefined)
})

const project = (id: string, name = id): HostedSpace => ({
  id,
  name,
  root: `/repos/${id}`,
  order: 0,
  hostId: 'local',
})

describe('SidebarProjectSwitcher', () => {
  it('draws the active project icon larger under the touch scale', () => {
    const glyph = (metrics: typeof TOUCH_ROW_METRICS | null) => {
      const { container, unmount } = render(
        <RowMetricsContext value={metrics}>
          <SidebarProjectSwitcher
            projects={[project('p1', 'Alpha')]}
            activeProjectId="p1"
            onSelectProject={vi.fn()}
          />
        </RowMetricsContext>,
      )
      const size = Number(container.querySelector('svg')?.getAttribute('width'))
      unmount()
      return size
    }
    expect(glyph(TOUCH_ROW_METRICS)).toBeGreaterThan(glyph(null))
  })

  it('names the active project and leaves it out of the icon list', () => {
    render(
      <SidebarProjectSwitcher
        projects={[project('p1', 'Alpha'), project('p2', 'Beta')]}
        activeProjectId="p1"
        onSelectProject={vi.fn()}
      />,
    )
    const heading = screen.getByTestId('active-project-name')
    expect(heading).toHaveTextContent('Alpha')
    expect(screen.queryByRole('button', { name: 'Alpha' })).toBeNull()
    expect(screen.getByRole('button', { name: 'Beta' })).toBeInTheDocument()
  })

  it('lists every other project and selects one on click', async () => {
    const onSelectProject = vi.fn()
    render(
      <SidebarProjectSwitcher
        projects={[project('p1'), project('p2'), project('p3')]}
        activeProjectId="p1"
        onSelectProject={onSelectProject}
      />,
    )
    expect(screen.getAllByTestId('space-mark')).toHaveLength(2)
    await userEvent.click(screen.getByRole('button', { name: 'p3' }))
    expect(onSelectProject).toHaveBeenCalledWith('p3')
  })

  it('lists every project when none is active', () => {
    render(
      <SidebarProjectSwitcher
        projects={[project('p1'), project('p2')]}
        onSelectProject={vi.fn()}
      />,
    )
    expect(screen.queryByTestId('active-project-name')).toBeNull()
    expect(screen.getAllByTestId('space-mark')).toHaveLength(2)
  })

  it('renders nothing with no projects', () => {
    const { container } = render(<SidebarProjectSwitcher projects={[]} onSelectProject={vi.fn()} />)
    expect(container).toBeEmptyDOMElement()
  })

  describe('editing the active project', () => {
    const renderActive = () =>
      render(
        <SidebarProjectSwitcher
          projects={[project('p1', 'Alpha'), project('p2', 'Beta')]}
          activeProjectId="p1"
          onSelectProject={vi.fn()}
        />,
      )

    it('double-clicking the name swaps in a focused inline input, not a dialog', () => {
      renderActive()
      fireEvent.doubleClick(screen.getByText('Alpha'))
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
      const input = screen.getByRole('textbox')
      expect(input).toHaveValue('Alpha')
      expect(input).toHaveFocus()
    })

    it.each([
      ['Enter renames the active project', 'Enter', [['p1', 'Gamma']]],
      ['Escape renames nothing', 'Escape', []],
    ])('%s and closes the editor', (_name, key, renames) => {
      renderActive()
      fireEvent.doubleClick(screen.getByText('Alpha'))
      const input = screen.getByRole('textbox')
      fireEvent.change(input, { target: { value: 'Gamma' } })
      fireEvent.keyDown(input, { key })
      expect(vi.mocked(performRenameProject).mock.calls).toEqual(renames)
      expect(screen.queryByRole('textbox')).not.toBeInTheDocument()
    })

    it("the active mark opens the icon picker and an emoji persists to that project's REST base", async () => {
      const user = userEvent.setup()
      renderActive()
      await user.click(screen.getByRole('button', { name: /edit alpha icon/i }))
      await user.click(await screen.findByRole('button', { name: /emoji/i }))
      await user.type(screen.getByPlaceholderText('Type an emoji…'), '🛰️')
      await user.keyboard('{Enter}')
      expect(apiFetch).toHaveBeenCalledWith('/v1/spaces/p1/icon/emoji', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ emoji: '🛰️' }),
      })
    })
  })
})

describe('the projects each host streams', () => {
  const h1 = streamDaemonFor('h1')
  function Switcher() {
    const projects = useSelect(selectSpaces)
    return (
      <SidebarProjectSwitcher projects={projects} activeProjectId="" onSelectProject={vi.fn()} />
    )
  }
  const streamProject = (id: string, name: string) =>
    act(() => {
      h1.deliver({
        t: 'entity',
        scope: 'spaces',
        kind: 'space',
        id,
        v: 1,
        data: projectDTO({ id, name }),
      })
      h1.deliver({ t: 'synced', scope: 'spaces' })
    })
  const mark = (name: RegExp) => screen.queryByRole('button', { name })

  let stopFollowing = () => {}
  beforeEach(async () => {
    resetHostWorld()
    stopFollowing = followSpaces()
    pairRemoteHost('h1', 'homelab-prox')
    await act(async () => getOrCreateHostRuntime('h1').getState().setStatus('up'))
  })
  afterEach(() => {
    stopFollowing()
    destroyHostRuntime('h1')
    resetHostWorld()
  })

  it("keeps a down host's projects listed", () => {
    render(<Switcher />)
    streamProject('p-r', 'Remote')
    expect(mark(/^Remote/)).toBeInTheDocument()

    act(() => {
      h1.drop()
      getOrCreateHostRuntime('h1').getState().setStatus('down')
    })

    expect(mark(/^Remote/)).toBeInTheDocument()
  })

  it("drops a removed host's projects at once", () => {
    render(<Switcher />)
    streamProject('p-r', 'Remote')

    act(() => useHostConfigStore.getState().removeHost('h1'))

    expect(mark(/^Remote/)).toBeNull()
  })
})
