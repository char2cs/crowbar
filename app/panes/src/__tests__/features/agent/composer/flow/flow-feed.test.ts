import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { followFlowFeed, takesFields, useBoxFlow } from '@/features/agent/composer/flow/flow-feed'
import { NO_DRAFT, type DraftTarget } from '@/entries/document/draft-target'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { seedChatPaneRecord } from '@/__tests__/__fixtures__/panes/view-state'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { flowSource, pushedFlow } from '@/__tests__/__fixtures__/composer/flow-source'

const asked = { question: 'What should happen?', submits: true }
const flowDraft = { ...NO_DRAFT, spaceId: 's1', flow: { ext: 'workflow', id: 'new' } }

beforeEach(() => {
  resetWindowPaneStoreForTests()
  seedChatPaneRecord(windowPaneStore, 'p1', 'draft-1', null)
})

const target = (draft: DraftTarget) =>
  act(() => windowPaneStore.getState().paneActions.holdDraftTarget('draft-1', draft))

describe('followFlowFeed', () => {
  it('holds what the shell pushed, hears each change, and forgets it when stopped', () => {
    target(flowDraft)
    const { result } = renderHook(() => useBoxFlow('p1'))
    const source = flowSource(asked)
    let stop = () => {}
    act(() => void (stop = followFlowFeed(source.client)))
    expect(result.current.flow).toEqual(asked)
    act(() => source.push({ ...asked, question: 'What should change?' }))
    expect(result.current.flow?.question).toBe('What should change?')
    act(() => source.push(null))
    expect(result.current).toMatchObject({ flow: null, gone: true })
    act(() => source.push(asked))
    act(() => stop())
    act(() => source.push({ ...asked, submits: false }))
    expect(result.current).toMatchObject({ flow: null, gone: false, missing: true })
  })
})

const plainDraft = { ...NO_DRAFT, spaceId: 's1' }
const fielded = { ...asked, submits: false }
const waiting = { flow: null, missing: true, gone: false, fields: false }

describe('useBoxFlow', () => {
  it.each([
    [
      'a flow that submits',
      flowDraft,
      asked,
      { flow: asked, missing: false, gone: false, fields: false },
    ],
    [
      'a flow that does not',
      flowDraft,
      fielded,
      { flow: fielded, missing: false, gone: false, fields: true },
    ],
    ['a flow not described yet', flowDraft, undefined, waiting],
    ['a flow that has gone', flowDraft, null, { ...waiting, gone: true }],
    [
      'no flow, whatever is held',
      plainDraft,
      asked,
      { flow: null, missing: false, gone: false, fields: true },
    ],
  ])('tells the box of a draft with %s', (_, draft, flow, expected) => {
    pushedFlow(flow)
    target(draft)
    expect(renderHook(() => useBoxFlow('p1')).result.current).toEqual(expected)
  })
})

describe('takesFields', () => {
  it.each([
    ['a flow that submits', flowDraft, asked, false],
    ['a flow that does not', flowDraft, fielded, true],
    ['a flow not described yet', flowDraft, undefined, false],
    ['a flow that has gone', flowDraft, null, false],
    ['a plain draft', NO_DRAFT, asked, true],
  ])('is told by %s', (_, draft, flow, expected) => {
    pushedFlow(flow)
    expect(takesFields(draft)).toBe(expected)
  })
})
