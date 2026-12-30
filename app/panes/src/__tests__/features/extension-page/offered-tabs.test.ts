import { describe, expect, it } from 'vitest'
import { nativeIconName, pageSpec, threadTabs } from '@/features/extension-page/offered-tabs'
import { gitExtension, reviewTab } from '@/__tests__/__fixtures__/extension-page/git-extension'

describe('offered tabs', () => {
  it.each([
    ['a thread', ['thread'], 1],
    ['every place', [], 1],
    ['any thread', ['any'], 1],
    ['a place this phone does not know', ['elsewhere'], 0],
    ['a folder and a thread', ['folder', 'thread'], 1],
    ['a folder', ['folder'], 0],
    ['its own threads', ['own-thread'], 0],
    ['a folder and its own threads', ['folder', 'own-thread'], 0],
  ])('counts a tab for %s', (_place, when, times) => {
    expect(threadTabs([gitExtension([{ ...reviewTab, when }])])).toHaveLength(times)
  })

  it('opens a tab for the thread it names, whatever extra params say', () => {
    const extension = gitExtension()
    const spec = pageSpec(
      { extension, tab: reviewTab },
      { threadId: 't1', workspaceId: 'w1', extra: { path: 'a', threadId: 'other' } },
    )
    expect(spec).toMatchObject({
      extensionName: 'Git',
      title: 'Branch review',
      params: { threadId: 't1', path: 'a' },
    })
  })

  it('names the declared icon as the native side does', () => {
    expect(nativeIconName('git-pull-request')).toBe('GitPullRequest')
  })
})
