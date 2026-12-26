import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { EditorStylesheet } from '@/features/editor/components/editor-stylesheet'

describe('EditorStylesheet', () => {
  it('renders one style element hiding the editor scrollbar and squaring the find bar', () => {
    const { container } = render(<EditorStylesheet />)
    const styles = container.querySelectorAll('style')
    expect(styles).toHaveLength(1)
    expect(styles[0]?.textContent).toContain('.editor-container::-webkit-scrollbar')
    expect(styles[0]?.textContent).toContain('.find-bar')
  })
})
