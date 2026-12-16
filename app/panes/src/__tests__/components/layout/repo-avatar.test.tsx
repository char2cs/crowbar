import { render, screen, fireEvent } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import { RepoAvatar } from '@/components/layout/repo-avatar'

describe('RepoAvatar', () => {
  it.each([
    ['the emoji variant for emoji: urls', { url: 'emoji:🦊' }, () => screen.getByText('🦊')],
    [
      'an img for icon urls',
      { url: '/v0/projects/p/repos/r/icon?v=1' },
      () => screen.getByRole('img', { name: 'repo' }),
    ],
    ['the letter fallback without a url', {}, () => screen.getByText('R')],
  ])('renders %s', (_name, source, find) => {
    render(<RepoAvatar avatar={{ label: 'R', color: 'avatar-rose', ...source }} name="repo" />)
    expect(find()).toBeInTheDocument()
  })

  it('falls back to the letter variant when the image fails to load', () => {
    render(
      <RepoAvatar
        avatar={{ url: '/v0/projects/p/repos/r/icon?v=1', label: 'R', color: 'avatar-rose' }}
        name="repo"
      />,
    )
    fireEvent.error(screen.getByRole('img', { name: 'repo' }))
    expect(screen.queryByRole('img')).not.toBeInTheDocument()
    expect(screen.getByText('R')).toBeInTheDocument()
  })
})
