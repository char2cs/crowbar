import { beforeEach, describe, expect, it } from 'vitest'
import {
  forgetDraftPick,
  pickForDraft,
  useDraftPickStore,
} from '@/features/agent/composer/draft/persist/draft-pick'

const held = (draftId: string) => useDraftPickStore.getState()[draftId]

beforeEach(() => useDraftPickStore.setState({}, true))

describe('draft picks', () => {
  it('adds each choice to what the draft already holds, apart from other drafts', () => {
    pickForDraft('d1', { model: 'sonnet' })
    pickForDraft('d1', { permissionLevel: 'trusted' })
    pickForDraft('d2', { effort: 'high' })

    expect(held('d1')).toEqual({
      provider: '',
      model: 'sonnet',
      effort: '',
      permissionLevel: 'trusted',
    })
    expect(held('d2')?.model).toBe('')

    forgetDraftPick('d1')
    expect(held('d1')).toBeUndefined()
    expect(held('d2')?.effort).toBe('high')
  })
})
