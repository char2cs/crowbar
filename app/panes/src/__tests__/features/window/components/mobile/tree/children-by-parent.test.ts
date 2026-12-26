import { describe, expect, it } from 'vitest'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { childrenByParent } from '@/features/window/components/mobile/tree/children-by-parent'

const row = (id: string, parentId: string | null, order: number): SidebarRow => ({
  id,
  parentId,
  order,
  label: id,
  kind: 'chat',
  workspaceId: 'ws-1',
  working: false,
  hasView: false,
})

describe('childrenByParent', () => {
  it('orders siblings, and puts a row whose parent is not listed at the root', () => {
    const byParent = childrenByParent([row('b', null, 1), row('a', 'gone', 0), row('c', 'b', 0)])
    expect(byParent.get(null)?.map((r) => r.id)).toEqual(['a', 'b'])
    expect(byParent.get('b')?.map((r) => r.id)).toEqual(['c'])
  })
})
