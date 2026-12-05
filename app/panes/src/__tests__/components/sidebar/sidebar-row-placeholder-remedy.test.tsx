import { describe, expect, it, vi, beforeEach } from 'vitest'
import { fireEvent, render, screen } from '@testing-library/react'
import { SidebarRow } from '@/components/sidebar/sidebar-row'
import { SidebarRowActions } from '@/components/sidebar/sidebar-row-actions'
import type { SidebarRow as SidebarRowType } from '@/components/sidebar/types/sidebar-row'
import { useDetachModalStore } from '@/features/window/stores/detach-modal-store'

vi.mock('@/features/window/stores/toast-store', () => ({
  toast: { error: vi.fn(), success: vi.fn(), info: vi.fn(), show: vi.fn() },
}))

const HELD_AT = '/Users/me/repro-data/repo-beta'

const heldRow: SidebarRowType = {
  id: 'chat-held',
  kind: 'branch',
  parentId: 'repo-home',
  order: 0,
  label: 'main',
  ownsWorktree: true,
  workspaceId: 'ws-held',
  working: false,
  hasView: false,
  branchName: 'main',
  locked: true,
  status: 'locked',
  isPlaceholder: true,
  needsProvisioning: false,
  heldByPath: HELD_AT,
  placeholderReason: `\`main\` is checked out at ${HELD_AT} — detach it to hand this branch to Crowbar.`,
}

function controlsOf(row: SidebarRowType): string[] {
  const { container } = render(
    <SidebarRowActions
      row={row}
      isProjectHome={false}
      expanded={false}
      subActionClass=""
      onCreate={vi.fn()}
      onTrash={vi.fn()}
      onToggleFold={vi.fn()}
    />,
  )
  return Array.from(container.querySelectorAll('[data-control]')).map(
    (el) => el.getAttribute('data-control') ?? '',
  )
}

beforeEach(() => {
  useDetachModalStore.setState({ target: null })
})

describe('a branch row whose worktree is held by somebody else', () => {
  it('offers the Detach its own copy names', () => {
    expect(controlsOf(heldRow)).toContain('detach')
  })

  it('offers no Retry while a holder still has the branch', () => {
    expect(controlsOf(heldRow)).not.toContain('retry-provision')
  })

  it('opens the detach modal on that branch and holder', () => {
    const { container } = render(
      <SidebarRowActions
        row={heldRow}
        isProjectHome={false}
        expanded={false}
        subActionClass=""
        onCreate={vi.fn()}
        onTrash={vi.fn()}
        onToggleFold={vi.fn()}
      />,
    )
    fireEvent.click(container.querySelector('[data-control="detach"]')!)
    expect(useDetachModalStore.getState().target).toEqual({
      wsId: 'ws-held',
      branch: 'main',
      heldByPath: HELD_AT,
    })
  })

  it('offers Retry instead once there is no holder left', () => {
    const controls = controlsOf({
      ...heldRow,
      needsProvisioning: true,
      heldByPath: '',
      placeholderReason: "Crowbar couldn't set up `main`. Retry to provision it.",
    })
    expect(controls).toContain('retry-provision')
    expect(controls).not.toContain('detach')
  })

  it('never offers a remedy on a row with a real worktree', () => {
    const controls = controlsOf({
      ...heldRow,
      isPlaceholder: false,
      heldByPath: '',
      placeholderReason: '',
    })
    expect(controls).not.toContain('detach')
    expect(controls).not.toContain('retry-provision')
  })
})

function hoverGlyph(container: HTMLElement) {
  const glyph = container.querySelector('[data-base-ui-tooltip-trigger]') as Element
  fireEvent.pointerEnter(glyph)
  fireEvent.mouseEnter(glyph)
  fireEvent.mouseMove(glyph)
  fireEvent.pointerMove(glyph)
}

describe('the glyph on a row with no worktree', () => {
  it('says why, not just that', async () => {
    const { container } = render(
      <SidebarRow
        row={{ ...heldRow, needsProvisioning: true }}
        depth={0}
        onOpen={vi.fn()}
        onCreate={vi.fn()}
      />,
    )
    const warning = container.querySelector('svg[aria-label="Branch needs provisioning"]')
    expect(warning).toBe(container.querySelector('[data-base-ui-tooltip-trigger]'))
    hoverGlyph(container)
    const tip = await screen.findByText(new RegExp(HELD_AT), {
      selector: '[data-slot="tooltip-content"]',
    })
    expect(tip).toBeTruthy()
  })

  it('explains the Lock it draws for the repo’s own checkout', async () => {
    const { container } = render(
      <SidebarRow row={heldRow} depth={0} onOpen={vi.fn()} onCreate={vi.fn()} />,
    )
    expect(container.querySelector('svg[aria-label="Branch needs provisioning"]')).toBeNull()
    hoverGlyph(container)
    expect(
      await screen.findByText(new RegExp(HELD_AT), { selector: '[data-slot="tooltip-content"]' }),
    ).toBeTruthy()
  })
})
