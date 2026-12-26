import { beforeEach, describe, expect, it, vi } from 'vitest'
import { IDBFactory } from 'fake-indexeddb'
import { loadSidebarUi, saveSidebarUi } from '@/lib/persistence/sidebar-ui'

beforeEach(() => {
  vi.stubGlobal('indexedDB', new IDBFactory())
})

describe('sidebar UI record', () => {
  it('is absent until something is saved', async () => {
    await expect(loadSidebarUi()).resolves.toBeUndefined()
  })

  it('reads back the last record saved, stamped with its time', async () => {
    await saveSidebarUi({ collapsedChatRows: ['a'] })
    await saveSidebarUi({ collapsedChatRows: ['b'], hostFilter: 'h1' })

    await expect(loadSidebarUi()).resolves.toEqual({
      collapsedChatRows: ['b'],
      hostFilter: 'h1',
      updatedAt: expect.any(Number),
    })
  })
})
