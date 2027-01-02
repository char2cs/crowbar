import { describe, expect, it, vi } from 'vitest'
import { ChangesEntry } from '@/changes/changes-entry'
import { DiscardModal } from '@/discard/discard-modal'
import { MoveToBranchModal } from '@/movetobranch/move-to-branch-modal'
import { RemoveRepoModal } from '@/removerepo/remove-repo-modal'
import { ReviewEntry } from '@/review/review-entry'
import { pageFromHash, routeFromHash } from '@/route'

const client = vi.hoisted(() => ({ onTheme: () => () => undefined }))

vi.mock('@crowbar/pane-sdk', () => ({ page: () => client, request: vi.fn(), modal: {} }))

describe('routeFromHash', () => {
  it.each([
    ['#changes', 'changes'],
    ['#review', 'review'],
    ['#discard', 'discard'],
    ['#remove-repo', 'remove-repo'],
    ['#move-to-branch', 'move-to-branch'],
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
    ['#move-to-branch', MoveToBranchModal],
    ['#changes', ChangesEntry],
    ['#review', ReviewEntry],
    ['', ChangesEntry],
  ])('mounts the page of %s', (hash, page) => {
    expect(pageFromHash(hash).props).toMatchObject({ children: { type: page } })
  })

  it.each([
    ['#discard', true],
    ['#remove-repo', true],
    ['#move-to-branch', true],
    ['#changes', false],
  ])('holds %s back until its parameters are there: %s', (hash, awaitsMount) => {
    expect(pageFromHash(hash).props).toMatchObject({ awaitsMount })
  })

  it.each([['#changes'], ['#review']])('hands the shared page client to %s', (hash) => {
    expect(pageFromHash(hash).props).toMatchObject({ client, children: { props: { client } } })
  })
})
