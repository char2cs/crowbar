import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { MarkdownBody } from '@/review/components/markdown/markdown-body'

describe('MarkdownBody', () => {
  it('renders blocks and inline formatting as elements', () => {
    render(
      <MarkdownBody
        source={'# Plan\n\nuse `code` and **bold**\n\n- [x] done\n\n```\nraw\n```\n\n> quoted'}
      />,
    )

    expect(screen.getByRole('heading', { level: 1, name: 'Plan' })).toBeTruthy()
    expect(screen.getByText('code').tagName).toBe('CODE')
    expect(screen.getByText('bold').tagName).toBe('STRONG')
    expect((screen.getByRole('checkbox') as HTMLInputElement).checked).toBe(true)
    expect(screen.getByText('raw').closest('pre')).not.toBeNull()
    expect(screen.getByText('quoted').closest('blockquote')).not.toBeNull()
  })

  it('links safe urls and never renders an unsafe one as a link', () => {
    render(<MarkdownBody source="[ok](https://example.test) [bad](javascript:alert(1))" />)

    expect(screen.getByRole('link', { name: 'ok' }).getAttribute('href')).toBe(
      'https://example.test',
    )
    expect(screen.queryByRole('link', { name: 'bad' })).toBeNull()
  })
})
