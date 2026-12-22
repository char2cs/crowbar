import { renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { followSlotFeed } from '@/features/agent/composer/slot/slot-feed'
import { useAttachFollow } from '@/features/agent/composer/slot/use-attach-follow'
import { pane } from '@/__tests__/__fixtures__/sdk/slot-pane'

describe('useAttachFollow', () => {
  it('hands the composer an extension attachment fence for each attach follow-up', () => {
    const { client, deliver } = pane()
    const stop = followSlotFeed(client)
    const insert = vi.fn()
    renderHook(() => useAttachFollow(insert))
    deliver({ kind: 'slot.composer.attach', typeId: 'draw.sketch', blobKey: 'blob-1' })
    expect(insert).toHaveBeenCalledWith('```attachment:draw.sketch:blob-1\nblob-1\n```')
    stop()
  })
})
