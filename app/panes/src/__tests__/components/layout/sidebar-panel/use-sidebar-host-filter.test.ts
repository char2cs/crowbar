import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { useSidebarHostFilter } from '@/components/layout/sidebar-panel/use-sidebar-host-filter'
import type { Project } from '@/lib/project/project'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'
import { readSelect, selectProjects } from '@/core/entities/selection/select'
import {
  destroyHostRuntime,
  getHostRuntime,
  getOrCreateHostRuntime,
} from '@/features/hosts/stores/host-runtime-registry'

const at = (project: Project, lastActivity: string): Project => ({
  ...project,
  lastActivity: new Date(lastActivity),
})

const PROJECTS = [
  projectOn('a', 'local'),
  at(projectOn('b-old', 'h1'), '2026-01-01T00:00:00Z'),
  at(projectOn('b-new', 'h1'), '2026-06-01T00:00:00Z'),
  projectOn('c', 'h2'),
]

function setup(activeProjectId: string | undefined, projects = PROJECTS) {
  const onSelectProject = vi.fn()
  const view = renderHook(
    (props: { active: string | undefined }) =>
      useSidebarHostFilter(projects, props.active, onSelectProject),
    { initialProps: { active: activeProjectId } },
  )
  return { ...view, onSelectProject }
}

beforeEach(() => {
  resetHostWorld()
})

describe('useSidebarHostFilter', () => {
  it('changes nothing with the local machine alone', () => {
    const { result } = setup('a', [projectOn('a', 'local'), projectOn('a2', 'local')])
    expect(result.current.hostIds).toEqual(['local'])
    expect(result.current.shown).toBeUndefined()
    expect(result.current.shownProjects.map((p) => p.id)).toEqual(['a', 'a2'])
  })

  describe('with two paired hosts', () => {
    beforeEach(() => {
      pairRemoteHost('h1', 'Build box')
      pairRemoteHost('h2', 'Laptop')
    })

    it('lists the local machine, then each paired host', () => {
      expect(setup('a').result.current.hostIds).toEqual(['local', 'h1', 'h2'])
    })

    it.each([
      {
        title: 'lists the active project’s host before any host is chosen',
        active: 'a',
        chosen: undefined,
        shown: 'local',
        ids: ['a'],
      },
      {
        title: 'lists only the chosen host’s projects',
        active: 'b-old',
        chosen: 'h1',
        shown: 'h1',
        ids: ['b-old', 'b-new'],
      },
    ])('$title', ({ active, chosen, shown, ids }) => {
      const { result } = setup(active)
      if (chosen) act(() => result.current.selectHost(chosen))
      expect(result.current.shown).toBe(shown)
      expect(result.current.shownProjects.map((p) => p.id)).toEqual(ids)
    })

    it('choosing a host opens its most recently active project', () => {
      const { result, onSelectProject } = setup('a')
      act(() => result.current.selectHost('h1'))
      expect(onSelectProject).toHaveBeenCalledExactlyOnceWith('b-new')
    })

    it('keeps the active project when it is already on the chosen host', () => {
      const { result, onSelectProject } = setup('b-old')
      act(() => result.current.selectHost('h1'))
      expect(onSelectProject).not.toHaveBeenCalled()
    })

    it('follows the active project to another host', () => {
      const { result, rerender } = setup('b-old')
      act(() => result.current.selectHost('h1'))
      rerender({ active: 'c' })
      expect(result.current.shown).toBe('h2')
      expect(result.current.shownProjects.map((p) => p.id)).toEqual(['c'])
    })

    it('leaves the hidden hosts’ projects subscribed and their connections alone', () => {
      loadProjects(...PROJECTS)
      getOrCreateHostRuntime('h2').getState().setStatus('up')
      const { result } = setup('b-old')
      act(() => result.current.selectHost('h1'))
      expect(result.current.shownProjects.map((p) => p.id)).not.toContain('c')
      expect(readSelect(selectProjects).map((p) => p.id)).toContain('c')
      expect(getHostRuntime('h2')?.getState().status).toBe('up')
      destroyHostRuntime('h2')
    })

    it('shows a chosen host without projects as empty and opens nothing', () => {
      pairRemoteHost('h3', 'Empty')
      const { result, onSelectProject } = setup('a')
      act(() => result.current.selectHost('h3'))
      expect(onSelectProject).not.toHaveBeenCalled()
      expect(result.current.shown).toBe('h3')
      expect(result.current.shownProjects).toEqual([])
    })
  })
})
