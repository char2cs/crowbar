import { describe, expect, it } from 'vitest'
import { pageUrl } from '@/features/extension-page/frame/page-url'

const url = (entry: string) =>
  pageUrl({ hostId: 'local', extensionId: 'git', typeId: 'ext.git.review', entry })

describe('pageUrl', () => {
  it.each([
    ['ui/index.html#review', '/v1/ext/git/ui/index.html?t=ext.git.review#review'],
    ['/ui/log.html', '/v1/ext/git/ui/log.html?t=ext.git.review'],
    ['index.html?a=1#x', '/v1/ext/git/ui/index.html?a=1&t=ext.git.review#x'],
  ])('names %s inside its own bundle', (entry, expected) => {
    expect(url(entry)).toBe(expected)
  })
})
