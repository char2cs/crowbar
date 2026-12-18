import { describe, expect, it } from 'vitest'
import { recentsRowOf, registerRecentsRow } from '@/components/sidebar/recents/recents-row-registry'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'

const chatRow = (label: string): SidebarRow => ({
  id: 'chat-1',
  kind: 'chat',
  parentId: null,
  order: 0,
  label,
  workspaceId: null,
  working: false,
  hasView: false,
})

describe('recents row registry', () => {
  it('finds a registered row until its unregister runs', () => {
    const unregister = registerRecentsRow(chatRow('first'))
    expect(recentsRowOf('chat-1')?.label).toBe('first')
    unregister()
    expect(recentsRowOf('chat-1')).toBeUndefined()
  })

  it('keeps the newer registration when a stale one unregisters late', () => {
    const stale = registerRecentsRow(chatRow('stale'))
    const unregisterFresh = registerRecentsRow(chatRow('fresh'))
    stale()
    expect(recentsRowOf('chat-1')?.label).toBe('fresh')
    unregisterFresh()
  })
})
