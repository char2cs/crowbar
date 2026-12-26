import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { SidebarRow } from '@/components/sidebar/sidebar-row'
import { SnapshotTree } from '@/features/window/components/mobile/tree/snapshot-tree'

const rows: SidebarRow[] = [
  { id: 'f', kind: 'folder', label: 'Ideas', parentId: null, order: 0 },
  { id: 'c', kind: 'chat', label: 'Fix pricing', parentId: 'f', order: 0 },
].map((r) => ({ ...r, workspaceId: 'ws-1', working: false, hasView: false }) as SidebarRow)

describe('SnapshotTree', () => {
  it('opens a chat, and folds a folder from its own row', () => {
    const onOpen = vi.fn()
    const onFold = vi.fn()
    render(<SnapshotTree rows={rows} collapsed={[]} onOpen={onOpen} onFold={onFold} />)
    fireEvent.click(screen.getByText('Fix pricing'))
    fireEvent.click(screen.getByText('Ideas'))
    expect(onOpen).toHaveBeenCalledWith('c')
    expect(onFold).toHaveBeenCalledWith('f')
  })

  it('leaves out the rows of a folded folder', () => {
    render(<SnapshotTree rows={rows} collapsed={['f']} onOpen={vi.fn()} onFold={vi.fn()} />)
    expect(screen.queryByText('Fix pricing')).toBeNull()
  })
})
