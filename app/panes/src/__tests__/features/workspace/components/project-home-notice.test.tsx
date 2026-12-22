import { render, screen } from '@testing-library/react'
import { afterEach, describe, it, expect, vi } from 'vitest'
import {
  destroyHostRuntime,
  getOrCreateHostRuntime,
} from '@/features/hosts/stores/host-runtime-registry'
import {
  loadProjects,
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'

vi.mock('@tanstack/react-router', () => ({
  useParams: () => ({ projectId: 'p1' }),
}))

import { ProjectHomeNotice } from '@/features/workspace/components/project-home-notice'

describe('ProjectHomeNotice', () => {
  afterEach(() => resetHostWorld())

  it('renders nothing for a listed Space', () => {
    loadProjects(projectOn('p1', 'local'))
    const { container } = render(<ProjectHomeNotice />)
    expect(container).toBeEmptyDOMElement()
  })

  describe('on an install that paired a remote host that is down', () => {
    afterEach(() => {
      resetHostWorld()
      destroyHostRuntime('h1')
    })

    it.each([
      [
        'says Project Home is unavailable while the only host that may hold it is down',
        'p-other',
        true,
      ],
      ['keeps showing a cached Space', 'p1', false],
    ])('%s', (_name, listed, noticeShown) => {
      pairRemoteHost('h1')
      getOrCreateHostRuntime('h1').getState().setStatus('down')
      loadProjects(projectOn(listed, 'local'))

      render(<ProjectHomeNotice />)

      expect(screen.queryByText(/connect to this project's host/i) !== null).toBe(noticeShown)
    })
  })
})
