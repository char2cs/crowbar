import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { TreeGuides } from '@/components/sidebar/tree-guide/tree-guides'

const geometry = { baseIndent: 6, indentSize: 10, previousDepth: 1, nextDepth: 1 }

describe('TreeGuides', () => {
  it('draws nothing for a root row', () => {
    const { container } = render(<TreeGuides depth={0} {...geometry} />)
    expect(container).toBeEmptyDOMElement()
  })

  it('draws one guide per level, carrying its target', () => {
    const { container } = render(
      <TreeGuides
        depth={2}
        {...geometry}
        targets={[{ path: 'src', name: 'src', isDir: true, isActive: true }, null]}
      />,
    )
    const guides = container.querySelectorAll('.file-tree-guide')
    expect(guides).toHaveLength(2)
    expect(guides[0]).toHaveAttribute('data-path', 'src')
    expect(guides[0]).toHaveAttribute('data-active', 'true')
    expect(guides[1]).not.toHaveAttribute('data-path')
  })
})
