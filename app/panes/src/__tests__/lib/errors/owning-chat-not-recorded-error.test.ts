import { describe, expect, it } from 'vitest'
import { OwningChatNotRecordedError } from '@/lib/errors/owning-chat-not-recorded-error'

describe('OwningChatNotRecordedError', () => {
  it('names the workspace', () => {
    const error = new OwningChatNotRecordedError('ws-1')
    expect(error.wsId).toBe('ws-1')
    expect(error.name).toBe('OwningChatNotRecordedError')
    expect(error.message).toBe('no owning chat recorded for workspace ws-1')
  })
})
