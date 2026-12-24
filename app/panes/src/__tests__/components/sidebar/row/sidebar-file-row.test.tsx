import { describe, expect, it, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { SidebarFileRow } from '@/components/sidebar/row/sidebar-file-row'
import { TreeGuides } from '@/components/sidebar/tree-guides'
import { SIDEBAR_FILE_ROW_HEIGHT } from '@/components/sidebar/row/sidebar-file-row-height'

describe('SidebarFileRow', () => {
  it('is a 26px button carrying icon, label, dimmed detail, badge and trailing slot', () => {
    render(
      <SidebarFileRow
        icon={<span data-testid="icon" />}
        label="client.ts"
        detail="src/api"
        badge={<span>M</span>}
        trailing={<span>trailing</span>}
      />,
    )
    const row = screen.getByRole('button', { name: /client\.ts/ })
    expect(SIDEBAR_FILE_ROW_HEIGHT).toBe(26)
    expect(row.style.height).toBe('26px')
    expect(row).toContainElement(screen.getByTestId('icon'))
    expect(row).toHaveTextContent('client.tsMsrc/apitrailing')
    expect(screen.getByText('client.ts')).toHaveAttribute('dir', 'auto')
    expect(screen.getByText('src/api')).toHaveAttribute('dir', 'auto')
  })

  it.each([
    {
      name: 'takes a caller height so a density setting can drive the pitch',
      row: <SidebarFileRow label="a" height={20} />,
      style: 'height',
      value: '20px',
    },
    {
      name: 'indents by depth from the base inset',
      row: <SidebarFileRow label="deep" depth={3} indentSize={10} baseIndent={6} />,
      style: 'paddingLeft',
      value: '36px',
    },
  ] as const)('$name', ({ row, style, value }) => {
    render(row)
    expect(screen.getByRole('button').style[style]).toBe(value)
  })

  it('opens on click and on Enter', async () => {
    const user = userEvent.setup()
    const onClick = vi.fn()
    render(<SidebarFileRow label="a.ts" onClick={onClick} />)
    await user.click(screen.getByRole('button'))
    screen.getByRole('button').focus()
    await user.keyboard('{Enter}')
    expect(onClick).toHaveBeenCalledTimes(2)
  })

  it('draws an editor in place of the label as a non-button row', () => {
    render(<SidebarFileRow label="ignored" editor={<input aria-label="name" />} />)
    expect(screen.queryByRole('button')).toBeNull()
    expect(screen.queryByText('ignored')).toBeNull()
    expect(screen.getByLabelText('name')).toBeInTheDocument()
  })

  it('draws one guide per level, carrying its target for delegated handlers', () => {
    const { container } = render(
      <SidebarFileRow
        label="leaf"
        depth={2}
        guides={
          <TreeGuides
            depth={2}
            baseIndent={6}
            indentSize={14}
            previousDepth={2}
            nextDepth={0}
            targets={[{ path: '/r/src', name: 'src', isDir: true, isActive: true }, null]}
          />
        }
      />,
    )
    const guides = container.querySelectorAll('.file-tree-guide')
    expect(guides).toHaveLength(2)
    expect(guides[0].getAttribute('data-file-path')).toBe('/r/src')
    expect(guides[1].getAttribute('data-file-path')).toBeNull()
  })

  it('keeps a control out of the button and indents the label past it', async () => {
    const user = userEvent.setup()
    const onClick = vi.fn()
    const onToggle = vi.fn()
    render(
      <SidebarFileRow
        label="a.ts"
        depth={1}
        indentSize={14}
        baseIndent={6}
        onClick={onClick}
        control={<input type="checkbox" aria-label="viewed" onChange={onToggle} />}
      />,
    )
    const box = screen.getByLabelText('viewed')
    expect(box.closest('button')).toBeNull()
    expect(screen.getByRole('button').style.paddingLeft).toBe('42px')
    await user.click(box)
    expect(onToggle).toHaveBeenCalledTimes(1)
    expect(onClick).not.toHaveBeenCalled()
  })
})
