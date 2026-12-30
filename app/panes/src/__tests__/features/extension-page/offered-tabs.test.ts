import { describe, expect, it } from 'vitest'
import { nativeIconName, pageSpec, threadTabs } from '@/features/extension-page/offered-tabs'
import { gitExtension, reviewTab } from '@/__tests__/__fixtures__/extension-page/git-extension'

describe('offered tabs', () => {
  it.each([
    [['thread'], 1],
    [['any'], 1],
    [[], 1],
    [['folder', 'thread'], 1],
    [['folder'], 0],
    [['own-thread'], 0],
    [['folder', 'own-thread'], 0],
  ])('offers a %j tab to a thread %i times', (when, times) => {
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
