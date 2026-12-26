import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { EditableProjectIcon } from '@/components/layout/project-icon/editable-project-icon'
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

describe('EditableProjectIcon', () => {
  const project = { id: 'p1', name: 'harbour' }

  beforeEach(() => {
    vi.clearAllMocks()
    apiFetch.mockResolvedValue(undefined)
  })

  it('draws the same mark ProjectIconMark draws, read-only surfaces included', () => {
    const { container } = render(<EditableProjectIcon project={project} size="lg" />)
    expect(container.querySelector('svg')).not.toBeNull()
  })

  it('clicking the mark opens the picker, without folding the header it sits in', async () => {
    const user = userEvent.setup({ delay: null })
    const onHeaderClick = vi.fn()
    render(
      <div onClick={onHeaderClick}>
        <EditableProjectIcon project={project} size="lg" />
      </div>,
    )
    await user.click(screen.getByRole('button', { name: /edit harbour icon/i }))
    expect(await screen.findByText('Icon')).toBeInTheDocument()
    expect(onHeaderClick).not.toHaveBeenCalled()
  })

  it('has no GitHub owner-avatar action — a project has no origin remote', async () => {
    const user = userEvent.setup({ delay: null })
    render(<EditableProjectIcon project={project} size="lg" />)
    await user.click(screen.getByRole('button', { name: /edit harbour icon/i }))
    await screen.findByText('Icon')
    expect(screen.queryByRole('button', { name: /github/i })).not.toBeInTheDocument()
  })

  it('resolves a stored image URL for the browser, same as the read-only mark', () => {
    const { container } = render(
      <EditableProjectIcon project={{ ...project, avatarUrl: '/v1/spaces/p1/icon' }} size="lg" />,
    )
    expect(container.querySelector('img')?.getAttribute('src')).toBe(
      `${apiUrl('/v1/spaces/p1/icon')}?v=0`,
    )
  })
})

describe('an editable project icon on a remote host', () => {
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

  it.each([
    {
      name: 'edits against its own host: an emoji is PUT to the qualified base',
      host: 'host-2',
      base: 'crowbar://host-2/v1/spaces/p1',
    },
    {
      name: 'edits against the local host: an emoji is PUT to the project’s own REST base',
      host: 'local',
      base: '/v1/spaces/p1',
    },
  ])('$name', async ({ host, base }) => {
    loadProjects(row(host))
    const user = userEvent.setup({ delay: null })
    render(<EditableProjectIcon project={project} size="lg" />)
    await user.click(screen.getByRole('button', { name: /edit harbour icon/i }))
    await user.click(await screen.findByRole('button', { name: /emoji/i }))
    await user.type(screen.getByPlaceholderText('Type an emoji…'), '🛰️')
    await user.keyboard('{Enter}')
    expect(apiFetch).toHaveBeenCalledWith(`${base}/icon/emoji`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ emoji: '🛰️' }),
    })
  })

  it('offers no editing until the host is known, and never throws getting there', () => {
    const { container } = render(<EditableProjectIcon project={project} size="lg" />)
    expect(screen.queryByRole('button', { name: /edit harbour icon/i })).toBeNull()
    expect(container.querySelector('img')).toBeNull()
    act(() => loadProjects(row('host-2')))
    expect(screen.getByRole('button', { name: /edit harbour icon/i })).toBeInTheDocument()
  })
})
