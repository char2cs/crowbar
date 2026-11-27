import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { WorkspaceRoute } from '@/features/tabs/components/workspace-route'

describe('WorkspaceRoute', () => {
  it.each([
    ['names the repo, the parent branch and the branch', 'shop', 'main', 'fix', 'shop/main/fix'],
    ['leaves out a parent that is the branch itself', 'shop', 'main', 'main', 'shop/main'],
    ['names a branch alone', undefined, undefined, 'fix', 'fix'],
  ])('%s', (_name, repoName, parentBranch, branch, path) => {
    render(<WorkspaceRoute repoName={repoName} parentBranch={parentBranch} branch={branch} />)
    expect(screen.getByTestId('chat-branch-header-route').textContent).toBe(path)
  })
})
