import { render, screen, fireEvent } from '@testing-library/react'
import { describe, it, expect } from 'vitest'
import { RepoAvatarImg } from '@/components/layout/project-icon/edit/repo-avatar-img'

describe('RepoAvatarImg', () => {
  it('recovers from an error when the src changes (new ?v= version)', () => {
    const fallback = <span>FB</span>
    const { rerender } = render(<RepoAvatarImg src="/icon?v=1" alt="repo" fallback={fallback} />)
    fireEvent.error(screen.getByRole('img'))
    expect(screen.getByText('FB')).toBeInTheDocument()

    rerender(<RepoAvatarImg src="/icon?v=2" alt="repo" fallback={fallback} />)
    expect(screen.getByRole('img')).toBeInTheDocument()
    expect(screen.queryByText('FB')).not.toBeInTheDocument()
  })

  it('renders the image with its src and alt', () => {
    render(<RepoAvatarImg src="/icon?v=1" alt="repo" fallback={<span>FB</span>} />)
    expect(screen.getByRole('img')).toHaveAttribute('src', '/icon?v=1')
    expect(screen.getByRole('img')).toHaveAttribute('alt', 'repo')
  })
})
