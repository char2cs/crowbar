import { fireEvent, render, screen } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import { ExtensionsTab } from '@/features/settings/components/extensions/extensions-tab'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { ExtensionDaemon } from '@/__tests__/__fixtures__/daemon/extension-daemon'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'

const api = vi.hoisted(() => ({ fetch: vi.fn() }))
vi.mock('@/lib/api/fetch', () => ({ apiFetch: api.fetch }))

let daemon: ExtensionDaemon

beforeEach(() => {
  daemon = new ExtensionDaemon()
  api.fetch.mockImplementation(daemon.fetch)
  resetHostWorld()
  pairRemoteHost('h1', 'lab')
  loadProjects(projectOn('p-remote', 'h1'))
  windowPaneStore.setState({ activeProjectId: 'p-remote' })
})

describe('ExtensionsTab', () => {
  it('reads the host of the shown Space, names it and writes there', async () => {
    render(<ExtensionsTab />)

    fireEvent.click(await screen.findByRole('button', { name: 'Review Git' }))
    expect(screen.getByText('On lab')).toBeInTheDocument()
    fireEvent.click(screen.getByRole('button', { name: 'Turn on' }))

    expect(daemon.reads).toContain('h1 /v1/extensions')
    expect(daemon.writes).toEqual([
      expect.objectContaining({ path: '/v1/extensions/git/enable', hostId: 'h1' }),
    ])
  })
})
