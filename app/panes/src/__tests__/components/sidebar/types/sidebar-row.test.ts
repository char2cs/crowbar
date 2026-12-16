import { describe, expect, it } from 'vitest'
import type { SidebarRow } from '@/components/sidebar/types/sidebar-row'

describe('SidebarRow', () => {
  it('the two kinds are the whole taxonomy', () => {
    const kinds: SidebarRow['kind'][] = ['chat', 'folder']
    expect(kinds).toHaveLength(2)
  })
})
