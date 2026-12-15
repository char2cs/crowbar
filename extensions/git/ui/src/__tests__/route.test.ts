import { describe, expect, it, vi } from 'vitest'
import { DiscardModal } from '@/discard/discard-modal'
import { RemoveRepoModal } from '@/removerepo/remove-repo-modal'
import { pageFromHash, routeFromHash } from '@/route'

vi.mock('@crowbar/pane-sdk', () => ({ request: vi.fn(), modal: {} }))

describe('routeFromHash', () => {
  it.each([
    ['#changes', 'changes'],
    ['#review', 'review'],
    ['#discard', 'discard'],
    ['#remove-repo', 'remove-repo'],
    ['', 'changes'],
    ['#unknown', 'changes'],
    ['#', 'changes'],
  ])('maps %j to %s', (hash, route) => {
    expect(routeFromHash(hash)).toBe(route)
  })
})

describe('pageFromHash', () => {
  it.each([
    ['#discard', DiscardModal],
    ['#remove-repo', RemoveRepoModal],
  ])('mounts the page of %s', (hash, page) => {
    expect(pageFromHash(hash)?.type).toBe(page)
  })

  it.each([['#changes'], ['#review'], ['']])('mounts no modal for %j', (hash) => {
    expect(pageFromHash(hash)).toBeNull()
  })
})
