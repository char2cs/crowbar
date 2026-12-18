import { expect, test } from 'vitest'
import type { Operation } from '@/core/entities/operation/operation'
import type { WorkspaceRouteKnowledge } from '@/lib/store/workspace-route-knowledge'
import { mergeRunsOn, shouldRedirectUnknownWorkspace } from '@/lib/store/workspace-route-guard'

const READ: WorkspaceRouteKnowledge = {
  workspaceIds: ['ws-base', 'ws-child', 'ws-default'],
  synced: true,
  merging: false,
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
  [
    'does not redirect while a merge folds the workspace',
    route('ghost'),
    { ...READ, merging: true },
    false,
  ],
]

test.each(REDIRECTS)('%s', (_name, target, knowledge, expected) => {
  expect(shouldRedirectUnknownWorkspace(target, knowledge)).toBe(expected)
})

const op = (kind: string, state: Operation['state']): Operation => ({
  ...{ id: kind, kind, subject: { kind: 'workspace', id: 'ws-child' }, projectId: 'p1' },
  ...{ label: kind, state, items: [], dismissed: false, version: 1, createdAt: '', updatedAt: '' },
})

test('only a running merge into the parent holds the guard, not other work on the workspace', () => {
  const push = op('git.push', 'running')
  const merge = op('workspace.merge_into_parent', 'running')
  expect(mergeRunsOn({ [push.id]: push }, 'ws-child')).toBe(false)
  expect(mergeRunsOn({ [merge.id]: merge }, 'ws-child')).toBe(true)
  expect(mergeRunsOn({ [merge.id]: { ...merge, state: 'succeeded' } }, 'ws-child')).toBe(false)
  expect(mergeRunsOn({ [merge.id]: merge }, 'ws-base')).toBe(false)
})
