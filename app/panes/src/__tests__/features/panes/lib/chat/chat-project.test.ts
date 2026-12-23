import { threadRecord } from '@/__tests__/__fixtures__/entities/space-entities'
import { describe, expect, it, beforeEach } from 'vitest'

import { resolveChatProjectId } from '@/features/panes/lib/chat/chat-project'
import {
  resetEntities,
  seedHomeTree,
  projectDTO,
  putEntities,
  seedRepos,
  type Chat,
  type Repo,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'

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

  it('answers null when nothing loaded can name a project', () => {
    expect(resolveChatProjectId('chat-nowhere')).toBeNull()
  })
})

const seedThread = () =>
  putEntities('thread', [threadRecord({ thread: 't-1', spaceId: 'project-a' })])
const seedSpace = () => putEntities('space', [projectDTO({ id: 'project-b' })])
const seedNothing = () => {}

describe('resolveChatProjectId through the hint', () => {
  it.each([
    ['finds the Space of the thread the hint names', seedThread, 't-1', 'project-a'],
    ['takes a Space root as its own Space', seedSpace, 'project-b', 'project-b'],
    ['answers null rather than guessing for a key nothing knows', seedNothing, 'ws-unknown', null],
  ])('%s', (_, seed, workspaceId, expected) => {
    seed()

    expect(resolveChatProjectId('chat-unlisted', workspaceId)).toBe(expected)
  })
})
