import { describe, expect, it } from 'vitest'
import {
  landingProject,
  projectsOnHost,
  shownHostOf,
  sidebarHostIds,
} from '@/features/hosts/lib/placement/host-filter'
import type { Host } from '@/features/hosts/types/host'
import type { Project } from '@/lib/project/project'

const project = (id: string, hostId: string, lastActivity = '2026-01-01T00:00:00Z'): Project => ({
  id,
  name: id,
  path: `/work/${id}`,
  lastActivity: new Date(lastActivity),
  hostId,
})

const remote = (id: string): Host => ({
  id,
  name: id,
  endpoint: `${id}.example:3737`,
  pairedFingerprint: '',
  clientId: '',
})

const HOSTS = ['local', 'h1', 'h2']
const PROJECTS = [project('a', 'local'), project('b', 'h1'), project('c', 'h2')]

describe('sidebarHostIds', () => {
  it('lists the local machine first, then every paired host', () => {
    expect(sidebarHostIds([remote('h1'), remote('h2')])).toEqual(HOSTS)
  })
})

describe('shownHostOf', () => {
  it.each([
    {
      title: 'shows the active project’s host before any host is chosen',
      chosen: '',
      hosts: HOSTS,
      active: 'b',
      expected: 'h1',
    },
    {
      title: 'shows the first host before any is chosen or a project is active',
      chosen: '',
      hosts: HOSTS,
      active: undefined,
      expected: 'local',
    },
    {
      title: 'shows the chosen host while the active project is on it',
      chosen: 'h1',
      hosts: HOSTS,
      active: 'b',
      expected: 'h1',
    },
    {
      title: 'shows the chosen host while no project is active',
      chosen: 'h1',
      hosts: HOSTS,
      active: undefined,
      expected: 'h1',
    },
    {
      title: 'follows the active project onto another host',
      chosen: 'h1',
      hosts: HOSTS,
      active: 'c',
      expected: 'h2',
    },
    {
      title: 'keeps a chosen host that has no project, whichever project is active',
      chosen: 'h3',
      hosts: [...HOSTS, 'h3'],
      active: 'a',
      expected: 'h3',
    },
    {
      title: 'shows the active project’s host once the chosen host is no longer paired',
      chosen: 'gone',
      hosts: HOSTS,
      active: 'c',
      expected: 'h2',
    },
    {
      title: 'reads a saved "all" as no choice',
      chosen: 'all',
      hosts: HOSTS,
      active: 'b',
      expected: 'h1',
    },
  ])('$title', ({ chosen, hosts, active, expected }) => {
    expect(shownHostOf(chosen, hosts, PROJECTS, active)).toBe(expected)
  })

  it('shows no host when there is only one, whatever was saved', () => {
    expect(shownHostOf('local', ['local'], [project('a', 'local')], 'a')).toBeUndefined()
  })
})

describe('projectsOnHost', () => {
  it('keeps every project when no host is shown', () => {
    expect(projectsOnHost(PROJECTS, undefined)).toBe(PROJECTS)
  })

  it('keeps one host’s projects in order', () => {
    const two = [...PROJECTS, project('d', 'h1')]
    expect(projectsOnHost(two, 'h1').map((p) => p.id)).toEqual(['b', 'd'])
  })
})

describe('landingProject', () => {
  it('is the host’s most recently active project', () => {
    const list = [
      project('old', 'h1', '2026-01-01T00:00:00Z'),
      project('new', 'h1', '2026-03-01T00:00:00Z'),
      project('other', 'h2', '2026-09-01T00:00:00Z'),
    ]
    expect(landingProject(list, 'h1')?.id).toBe('new')
  })

  it('is the first when none has an activity time', () => {
    const list = [project('x', 'h1', 'nope'), project('y', 'h1', 'nope')]
    expect(landingProject(list, 'h1')?.id).toBe('x')
  })

  it('is nothing for a host without projects', () => {
    expect(landingProject(PROJECTS, 'h3')).toBeUndefined()
  })
})
