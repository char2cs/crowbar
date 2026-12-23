import { describe, expect, it } from 'vitest'
import {
  isSamePage,
  newExtensionPage,
  pageTypeId,
  patchExtensionPage,
} from '@/features/extension-page/content/page-type'
import type { ExtensionPageSpec } from '@/features/extension-page/content/extension-page-spec'

const spec: ExtensionPageSpec = {
  type: 'extensionPage',
  extensionId: 'git',
  extensionName: 'Git',
  tabId: 'review',
  title: 'Branch review',
  icon: 'git-pull-request',
  params: { threadId: 't1' },
  workspaceId: 'w1',
}

describe('extension page content', () => {
  it('names the tab after its title and keeps one per thread and type', () => {
    const page = newExtensionPage(spec, 'b1')
    expect(page).toMatchObject({ id: 'b1', name: 'Branch review', path: 'ext://git/review/b1' })
    expect(pageTypeId(page)).toBe('ext.git.review')
    expect(isSamePage(page, spec)).toBe(true)
    expect(isSamePage(page, { ...spec, params: { threadId: 't2' } })).toBe(false)
    expect(isSamePage(page, { ...spec, tabId: 'log' })).toBe(false)
  })

  it('takes only what a patch names', () => {
    const page = newExtensionPage(spec, 'b1')
    patchExtensionPage(page, { state: { view: 'files' } })
    patchExtensionPage(page, { title: 'Renamed' })
    expect(page).toMatchObject({
      name: 'Renamed',
      state: { view: 'files' },
      params: { threadId: 't1' },
    })
  })
})
