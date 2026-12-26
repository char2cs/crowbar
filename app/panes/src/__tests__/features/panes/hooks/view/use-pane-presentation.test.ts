import { renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { PaneViewPresentation } from '@/features/agent/hooks/pane/pane-view-presentation'

const measured = vi.hoisted(() => ({ current: 'side-by-side' as PaneViewPresentation }))
vi.mock('@/features/agent/hooks/chat/use-chat-presentation', () => ({
  usePaneViewPresentation: () => measured.current,
}))

import { usePanePresentation } from '@/features/panes/hooks/view/use-pane-presentation'

const container = { current: null }

function present(
  presentation: PaneViewPresentation,
  pane: Partial<Parameters<typeof usePanePresentation>[0]>,
  side: 'left' | 'right' = 'left',
) {
  measured.current = presentation
  const full = { chatId: null, editorOpen: false, editorTabIds: [], chatSelected: true, ...pane }
  return renderHook(() => usePanePresentation(full, side, container)).result.current
}

const chatWithTab = { chatId: 'c1', editorOpen: true, editorTabIds: ['t1'] }

describe('usePanePresentation', () => {
  it.each([
    [
      'a chatless pane',
      'side-by-side',
      {},
      { showTopLevelHeader: true, chatFillsPane: false, editorViewHidden: false },
    ],
    [
      'a chat with nothing else',
      'side-by-side',
      { chatId: 'c1' },
      { chatFillsPane: true, showTopLevelHeader: true, editorViewHidden: true },
    ],
    [
      'a chat beside its editor',
      'side-by-side',
      chatWithTab,
      {
        chatVisibleAlongsideEditor: true,
        showTopLevelHeader: false,
        editorViewHidden: false,
        isStacked: false,
      },
    ],
    [
      'a chat stacked over its editor',
      'stacked',
      chatWithTab,
      { isStacked: true, editorFacingChatEdge: 'top', chatIsFirst: true },
    ],
    [
      'tabs with the chat selected',
      'tabs',
      { ...chatWithTab, chatSelected: true },
      { showChatTab: true, chatViewHidden: false, editorViewHidden: true },
    ],
    [
      'tabs with an editor tab selected',
      'tabs',
      { ...chatWithTab, chatSelected: false },
      { showChatTab: true, chatViewHidden: true, editorViewHidden: false },
    ],
  ] as const)('derives the layout of %s', (_, presentation, pane, expected) => {
    expect(present(presentation, pane)).toMatchObject(expected)
  })

  it.each([
    ['left', true, 'left'],
    ['right', false, 'right'],
  ] as const)(
    'with the sidebar on the %s the chat first is %s and faces %s',
    (side, chatIsFirst, edge) => {
      expect(present('side-by-side', chatWithTab, side)).toMatchObject({
        chatIsFirst,
        editorFacingChatEdge: edge,
      })
    },
  )
})
