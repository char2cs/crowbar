import { act, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi, beforeEach, afterEach } from 'vitest'
import { EditableRepoIcon } from '@/components/layout/repo-icon-mark'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/remote-host'

const { apiFetch } = vi.hoisted(() => ({ apiFetch: vi.fn() }))
vi.mock('@/lib/api/fetch', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api/fetch')>()),
  apiFetch,
}))

type RepoIconSource = Parameters<typeof EditableRepoIcon>[0]['repo']

function RepoIconMark({
  repo,
  size,
}: {
  repo: RepoIconSource
  size: Parameters<typeof EditableRepoIcon>[0]['size']
}) {
  return <EditableRepoIcon repo={repo} projectId="p1" repoId="r1" size={size} />
}

describe('RepoIconMark', () => {
  beforeEach(() => resetHostWorld())

  const repo: RepoIconSource = {
    name: 'crowbar',
    avatarLabel: 'C',
    avatarColor: 'bg-indigo-700',
  }

  it('renders the emoji the avatarURL sentinel carries', () => {
    const { container } = render(
      <RepoIconMark repo={{ ...repo, avatarURL: 'emoji:🚀' }} size="lg" />,
    )
    expect(container.textContent).toBe('🚀')
    expect(container.querySelector('img')).toBeNull()
  })
})

describe('EditableRepoIcon', () => {
  const repo: RepoIconSource = {
    name: 'crowbar',
    avatarLabel: 'C',
    avatarColor: 'bg-indigo-700',
  }

  beforeEach(() => {
    vi.clearAllMocks()
    apiFetch.mockResolvedValue(undefined)
  })

  it('draws the same mark RepoIconMark draws, read-only surfaces included', () => {
    const { container } = render(
      <EditableRepoIcon repo={repo} projectId="p1" repoId="r1" size="lg" />,
    )
    expect(container.textContent).toBe('C')
  })

  it('clicking the mark opens the picker, without navigating the row it sits in', async () => {
    const user = userEvent.setup()
    const onRowClick = vi.fn()
    render(
      <div onClick={onRowClick}>
        <EditableRepoIcon repo={repo} projectId="p1" repoId="r1" size="lg" />
      </div>,
    )
    await user.click(screen.getByRole('button', { name: /edit crowbar icon/i }))
    expect(await screen.findByText('Icon')).toBeInTheDocument()
    expect(onRowClick).not.toHaveBeenCalled()
  })

  it('offers the GitHub owner-avatar action a repo has, that a project does not', async () => {
    const user = userEvent.setup()
    render(<EditableRepoIcon repo={repo} projectId="p1" repoId="r1" size="lg" />)
    await user.click(screen.getByRole('button', { name: /edit crowbar icon/i }))
    expect(await screen.findByRole('button', { name: /github/i })).toBeInTheDocument()
  })

  it('setting an emoji PUTs it to this repo’s own REST base and persists it', async () => {
    const user = userEvent.setup()
    render(<EditableRepoIcon repo={repo} projectId="p1" repoId="r1" size="lg" />)
    await user.click(screen.getByRole('button', { name: /edit crowbar icon/i }))
    await user.click(await screen.findByRole('button', { name: /emoji/i }))
    await user.type(screen.getByPlaceholderText('Type an emoji…'), '🚀')
    await user.keyboard('{Enter}')
    expect(apiFetch).toHaveBeenCalledWith('/v0/projects/p1/repos/r1/icon/emoji', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ emoji: '🚀' }),
    })
  })

  it('splits an emoji avatarURL into IconPopover’s separate emoji prop, not iconUrl', async () => {
    const user = userEvent.setup()
    render(
      <EditableRepoIcon
        repo={{ ...repo, avatarURL: 'emoji:🛰️' }}
        projectId="p1"
        repoId="r1"
        size="lg"
      />,
    )
    await user.click(screen.getByRole('button', { name: /edit crowbar icon/i }))
    await screen.findByText('Icon')
    expect(screen.getAllByText('🛰️').length).toBeGreaterThanOrEqual(1)
    expect(screen.queryByRole('img')).not.toBeInTheDocument()
  })
})

describe('EditableRepoIcon on a remote host', () => {
  const repo: RepoIconSource = { name: 'crowbar', avatarLabel: 'C', avatarColor: 'bg-indigo-700' }
  const loadRow = (hostId: string) => loadProjects(projectOn('p1', hostId))

  beforeEach(() => {
    vi.clearAllMocks()
    apiFetch.mockResolvedValue(undefined)
    resetHostWorld()
    pairRemoteHost('host-2')
  })

  afterEach(() => resetHostWorld())

  it('PUTs an emoji to the repo’s qualified base', async () => {
    loadRow('host-2')
    const user = userEvent.setup()
    render(<EditableRepoIcon repo={repo} projectId="p1" repoId="r1" size="lg" />)
    await user.click(screen.getByRole('button', { name: /edit crowbar icon/i }))
    await user.click(await screen.findByRole('button', { name: /emoji/i }))
    await user.type(screen.getByPlaceholderText('Type an emoji…'), '🚀')
    await user.keyboard('{Enter}')
    expect(apiFetch).toHaveBeenCalledWith('crowbar://host-2/v0/projects/p1/repos/r1/icon/emoji', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ emoji: '🚀' }),
    })
  })

  it('draws the read-only mark, without throwing, until the host is known', () => {
    const { container } = render(
      <EditableRepoIcon repo={repo} projectId="p1" repoId="r1" size="lg" />,
    )
    expect(container.textContent).toBe('C')
    expect(screen.queryByRole('button', { name: /edit crowbar icon/i })).toBeNull()
    act(() => loadRow('host-2'))
    expect(screen.getByRole('button', { name: /edit crowbar icon/i })).toBeInTheDocument()
  })
})
