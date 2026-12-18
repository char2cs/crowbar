import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { MarkdownFrontmatterBanner } from '@/features/editor/markdown/plate/edit/markdown-frontmatter-banner'

describe('MarkdownFrontmatterBanner', () => {
  it.each([
    ['unix line ending', '---\ntitle: A\n---\n'],
    ['windows line ending', '---\r\ntitle: A\r\n---\r\n'],
  ])('shows the frontmatter without its trailing %s', (_name, frontmatter) => {
    render(<MarkdownFrontmatterBanner frontmatter={frontmatter} />)

    expect(screen.getByText('Frontmatter')).toBeInTheDocument()
    const block = screen.getByText(/title: A/)
    expect(block.textContent?.endsWith('---')).toBe(true)
  })
})
