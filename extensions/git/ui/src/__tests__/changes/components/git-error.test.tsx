import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { GitError } from '@/changes/components/git-error'

describe('GitError', () => {
  it('says git cannot read the workspace and why', () => {
    render(<GitError reason="not a git repository" />)
    expect(screen.getByRole('alert').textContent).toBe(
      "Git can't read this workspacenot a git repository",
    )
  })
})
