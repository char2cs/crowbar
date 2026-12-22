import { describe, expect, it, beforeEach } from 'vitest'

import { resolveChatProjectId } from '@/features/panes/lib/chat/chat-project'
import {
  resetEntities,
  seedHome,
  seedHomeTree,
  seedRepos,
  type Chat,
  type Repo,
  type Workspace,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

const workspace = (id: string): Workspace => ({ id, branch: id, age: '1m' })

const chat = (id: string, workspaceId: string): Chat => ({
  id,
  repoId: 'repo-1',
  workspaceId,
  title: id,
  order: 0,
})

const repo = (over: Partial<Repo>): Repo => ({
  id: 'repo-1',
  name: 'repo',
  avatarLabel: 'R',
  avatarColor: '#000',
  workspaces: [],
  ...over,
})

beforeEach(() => {
  resetEntities()
  seedRepos([])
})

describe('resolveChatProjectId', () => {
  it("reads a repo chat's project straight off the repo that lists it", () => {
    seedRepos([
      repo({
        id: 'repo-1',
        projectId: 'project-a',
        chats: [chat('chat-1', 'ws-1')],
      }),
    ])

    expect(resolveChatProjectId('chat-1')).toBe('project-a')
  })

  it('resolves a PROJECT-HOME chat off its own entity, never through repos', () => {
    seedHomeTree('project-b', { chats: [chat('chat-home', 'ws-home-b')], folders: [] })

    expect(resolveChatProjectId('chat-home')).toBe('project-b')
  })

  it("falls back to the row's own workspace hint when no list names the chat", () => {
    seedRepos([
      repo({
        id: 'repo-1',
        projectId: 'project-a',
        workspaces: [workspace('ws-1')],
      }),
    ])

    expect(resolveChatProjectId('chat-unlisted', 'ws-1')).toBe('project-a')
  })

  it('answers null when nothing loaded can name a project', () => {
    expect(resolveChatProjectId('chat-nowhere')).toBeNull()
  })
})

const seedForkRepo = () =>
  seedRepos([repo({ id: 'repo-1', projectId: 'project-a', workspaces: [workspace('ws-1')] })])
const seedMainRepo = () =>
  seedRepos([repo({ id: 'repo-1', projectId: 'project-a', defaultWorkspaceId: 'ws-main' })])
const seedProjectHome = () => seedHome('project-b', 'ws-home-b')
const seedNothing = () => {}

describe('resolveChatProjectId through the workspace hint', () => {
  it.each([
    ["finds a fork's project through its repo", seedForkRepo, 'ws-1', 'project-a'],
    ["finds the repo-home workspace's project too", seedMainRepo, 'ws-main', 'project-a'],
    [
      'finds a PROJECT HOME workspace, which rides no repo at all',
      seedProjectHome,
      'ws-home-b',
      'project-b',
    ],
    [
      'answers null rather than guessing for a workspace nothing knows',
      seedNothing,
      'ws-unknown',
      null,
    ],
  ])('%s', (_, seed, workspaceId, expected) => {
    seed()

    expect(resolveChatProjectId('chat-unlisted', workspaceId)).toBe(expected)
  })
})
