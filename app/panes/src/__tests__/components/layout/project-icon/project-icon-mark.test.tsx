import { act, render } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { ProjectIconMark } from '@/components/layout/project-icon/project-icon-mark'
import { apiUrl } from '@/lib/api/fetch'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'

const { apiFetch } = vi.hoisted(() => ({ apiFetch: vi.fn() }))
vi.mock('@/lib/api/fetch', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/fetch')>()),
  apiFetch,
}))

describe('ProjectIconMark', () => {
  const project = { id: 'p1', name: 'Crowbar' }

  it('draws the Library default when the project has no icon', () => {
    const { container } = render(<ProjectIconMark project={project} size="lg" />)

    expect(container.querySelector('svg')).not.toBeNull()
    expect(container.querySelector('img')).toBeNull()
  })

  it('prefers an emoji over an uploaded image', () => {
    const { container } = render(
      <ProjectIconMark
        project={{ ...project, avatarEmoji: '🚀', avatarUrl: '/v1/spaces/p1/icon' }}
        size="lg"
      />,
    )

    expect(container.textContent).toBe('🚀')
    expect(container.querySelector('img')).toBeNull()
    expect(container.querySelector('svg')).toBeNull()
  })

  it('resolves the image URL for the browser', () => {
    const { container } = render(
      <ProjectIconMark project={{ ...project, avatarUrl: '/v1/spaces/p1/icon' }} size="lg" />,
    )

    expect(container.querySelector('img')?.getAttribute('src')).toBe(apiUrl('/v1/spaces/p1/icon'))
  })

  it.each([
    ['lg', '16'],
    ['md', '14'],
  ] as const)(
    'scales the default glyph by size %s, so one component serves row and pill',
    (size, glyph) => {
      const { container } = render(<ProjectIconMark project={project} size={size} />)

      expect(container.querySelector('svg')).toHaveAttribute('width', glyph)
    },
  )

  describe('cache-busting', () => {
    const url = '/v1/spaces/p1/icon?v=3'

    it('leaves the daemon-versioned URL alone for read-only surfaces', () => {
      const { container } = render(
        <ProjectIconMark project={{ ...project, avatarUrl: url }} size="md" />,
      )

      expect(container.querySelector('img')?.getAttribute('src')).toBe(apiUrl(url))
    })

    it('stacks its own version for a surface that can change the icon', () => {
      const { container } = render(
        <ProjectIconMark project={{ ...project, avatarUrl: url }} size="lg" version={7} />,
      )

      expect(container.querySelector('img')?.getAttribute('src')).toBe(`${apiUrl(url)}&v=7`)
    })
  })
})

describe('a project on a remote host', () => {
  const project = { id: 'p1', name: 'harbour', avatarUrl: '/v1/spaces/p1/icon?v=1' }
  const row = (hostId: string) => projectOn('p1', hostId)

  beforeEach(() => {
    vi.clearAllMocks()
    apiFetch.mockResolvedValue(undefined)
    ;(window as { __TAURI_INTERNALS__?: unknown }).__TAURI_INTERNALS__ = {}
    resetHostWorld()
    pairRemoteHost('host-2')
  })

  afterEach(() => {
    delete (window as { __TAURI_INTERNALS__?: unknown }).__TAURI_INTERNALS__
    resetHostWorld()
  })

  it('loads the image from its own host', () => {
    loadProjects(row('host-2'))
    const { container } = render(<ProjectIconMark project={project} size="lg" />)
    expect(container.querySelector('img')?.getAttribute('src')).toBe(
      'crowbar://host-2/v1/spaces/p1/icon?v=1',
    )
  })

  it.each([
    ['the project list has not loaded', () => undefined],
    ['its host is not configured', () => loadProjects(row('gone'))],
  ])('draws the default mark, with no image, while %s', (_why, arrange) => {
    arrange()
    const { container } = render(<ProjectIconMark project={project} size="lg" />)
    expect(container.querySelector('svg')).not.toBeNull()
    expect(container.querySelector('img')).toBeNull()
  })

  it('swaps the default mark for the image once the project’s row arrives', () => {
    const { container } = render(<ProjectIconMark project={project} size="lg" />)
    expect(container.querySelector('img')).toBeNull()
    act(() => loadProjects(row('host-2')))
    expect(container.querySelector('img')?.getAttribute('src')).toBe(
      'crowbar://host-2/v1/spaces/p1/icon?v=1',
    )
  })
})
