import { beforeEach, describe, expect, it } from 'vitest'
import {
  footerPath,
  questionKey,
  shownQuestion,
} from '@/features/agent/composer/new-thread-footer/slot-pull/footer-question'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { resetEntities, seedProjects } from '@/__tests__/__fixtures__/entities/sidebar-entities'
import type { HostedSpace } from '@/core/entities/hosted-space'
import type { DraftTarget } from '@/entries/document/draft-target'

const target: DraftTarget = { spaceId: 's1', folderId: 'f1', parentThreadId: '', mode: 'new' }

function show(chatId: string, over: Partial<DraftTarget> = {}): void {
  const { paneActions } = windowPaneStore.getState()
  paneActions.openChat(chatId, { projectId: 's1', workspaceId: 's1' })
  paneActions.holdDraftTarget(chatId, { ...target, ...over })
}

beforeEach(() => {
  resetWindowPaneStoreForTests()
  resetEntities()
  const spaces = [
    { id: 's1', name: 'one', path: '/one' },
    { id: 's2', name: 'two', path: '/two', hostId: 'unpaired' },
  ]
  seedProjects(spaces as unknown as HostedSpace[])
})

describe('shownQuestion', () => {
  it('asks about the shown draft on its Space’s host', () => {
    show('draft-1')

    expect(shownQuestion()).toEqual({
      draftId: 'draft-1',
      hostId: 'local',
      spaceId: 's1',
      folderId: 'f1',
      mode: 'new',
    })
  })

  it.each([
    ['a thread', 'c1', {}],
    ['a draft that names no Space', 'draft-1', { spaceId: '' }],
    ['a draft whose Space’s host is not paired', 'draft-1', { spaceId: 's2' }],
  ])('asks nothing about %s', (_name, chatId, over) => {
    show(chatId, over)

    expect(shownQuestion()).toBeNull()
    expect(questionKey(shownQuestion())).toBe('')
  })
})

describe('footerPath', () => {
  it('carries the Space, the folder and the mode, escaped', () => {
    const question = { draftId: 'd', hostId: 'local', spaceId: 's 1', folderId: 'a&b/c' }

    expect(footerPath({ ...question, mode: 'import' })).toBe(
      '/v1/slots/new-thread.footer?space=s%201&folder=a%26b%2Fc&mode=import',
    )
  })
})
