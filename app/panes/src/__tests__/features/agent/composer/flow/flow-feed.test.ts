import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it } from 'vitest'
import { flowSubmits, followFlowFeed, useBoxFlow } from '@/features/agent/composer/flow/flow-feed'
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
    expect(result.current).toEqual(asked)
    act(() => source.push({ ...asked, question: 'What should change?' }))
    expect(result.current?.question).toBe('What should change?')
    act(() => source.push(null))
    expect(result.current).toBeNull()
    act(() => source.push(asked))
    act(() => stop())
    act(() => source.push({ ...asked, submits: false }))
    expect(result.current).toBeNull()
  })
})

describe('useBoxFlow', () => {
  it.each([
    ['a draft with a flow', flowDraft, asked],
    ['a plain draft, whatever is still held', { ...NO_DRAFT, spaceId: 's1' }, null],
  ])('gives %s its flow', (_, draft, expected) => {
    pushedFlow(asked)
    target(draft)
    expect(renderHook(() => useBoxFlow('p1')).result.current).toEqual(expected)
  })
})

describe('flowSubmits', () => {
  it.each([
    ['a flow that submits', flowDraft, asked, true],
    ['a flow that does not', flowDraft, { ...asked, submits: false }, false],
    ['a flow the shell has not described yet', flowDraft, null, false],
    ['a plain draft', NO_DRAFT, asked, false],
  ])('is told by %s', (_, draft, flow, expected) => {
    pushedFlow(flow)
    expect(flowSubmits(draft)).toBe(expected)
  })
})
