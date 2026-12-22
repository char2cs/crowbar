import { expect, test } from 'vitest'
import type { WorkspaceRouteKnowledge } from '@/lib/store/workspace-route-knowledge'
import { shouldRedirectUnknownWorkspace } from '@/lib/store/workspace-route-guard'

const READ: WorkspaceRouteKnowledge = {
  workspaceIds: ['ws-base', 'ws-child', 'ws-default'],
  synced: true,
}

const route = (wsId: string | undefined, repoId = 'repo-1') => ({ projectId: 'p1', repoId, wsId })

const COLD: WorkspaceRouteKnowledge = { ...READ, workspaceIds: [], synced: false }

const REDIRECTS: Array<[string, ReturnType<typeof route>, WorkspaceRouteKnowledge, boolean]> = [
  [
    'does not redirect before the daemon has answered, for a known id',
    route('ws-base'),
    COLD,
    false,
  ],
  [
    'does not redirect before the daemon has answered, for an unknown id',
    route('ghost'),
    { ...READ, synced: false },
    false,
  ],
  ['does not redirect when the workspace exists', route('ws-base'), READ, false],
  ['does not redirect when a child workspace exists', route('ws-child'), READ, false],
  ['redirects once the daemon has answered and the id is not known', route('ghost'), READ, true],
  ['redirects an unknown id in an unknown repo', route('ghost', 'repo-gone'), READ, true],
  ['has nothing to guard without an id', route(undefined), READ, false],
  ['does not redirect for a default workspace id', route('ws-default'), READ, false],
]

test.each(REDIRECTS)('%s', (_name, target, knowledge, expected) => {
  expect(shouldRedirectUnknownWorkspace(target, knowledge)).toBe(expected)
})
