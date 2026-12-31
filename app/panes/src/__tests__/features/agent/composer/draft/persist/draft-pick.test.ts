import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import {
  forgetDraftPick,
  pickForDraft,
  useDraftPick,
} from '@/features/agent/composer/draft/persist/draft-pick'

const NOTHING = { provider: '', model: '', effort: '', permissionLevel: '' }
const held = (draftId: string) => renderHook(() => useDraftPick(draftId)).result

beforeEach(() => localStorage.clear())

describe('draft picks', () => {
  it('adds each choice to what the draft already holds, apart from other drafts', () => {
    const first = held('d1')
    act(() => {
      pickForDraft('d1', { model: 'sonnet' })
      pickForDraft('d1', { permissionLevel: 'trusted' })
      pickForDraft('d2', { effort: 'high' })
    })

    expect(first.current).toEqual({ ...NOTHING, model: 'sonnet', permissionLevel: 'trusted' })
    expect(held('d2').current.model).toBe('')

    act(() => forgetDraftPick('d1'))
    expect(first.current).toEqual(NOTHING)
    expect(held('d2').current.effort).toBe('high')
  })

  it('are there again in another page', async () => {
    pickForDraft('d1', { model: 'sonnet' })
    vi.resetModules()
    const page = await import('@/features/agent/composer/draft/persist/draft-pick')
    const { result } = renderHook(() => page.useDraftPick('d1'))
    expect(result.current.model).toBe('sonnet')
  })
})
