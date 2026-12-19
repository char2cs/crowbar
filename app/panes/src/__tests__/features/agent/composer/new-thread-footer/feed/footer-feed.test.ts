import { describe, expect, it, vi } from 'vitest'
import {
  followFooterFeed,
  useFooterFeed,
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/composer/new-thread-footer/footer-feed.test.ts
} from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { SlotFooterState } from '@/sdk/slot/footer/slot-footer-state'
=======
} from '@/features/agent/composer/new-thread-footer/feed/footer-feed'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { SlotFooterState } from '@/sdk/slot/footer/slot-footer-state'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/composer/new-thread-footer/feed/footer-feed.test.ts

const footer: SlotFooter = { extensionId: 'git', fields: [], submit: 'git.create' }
const waiting: SlotFooterState = { waiting: ['git'], didNotAnswer: [] }

type FooterListener = (footers: SlotFooter[]) => void
type StateListener = (state: SlotFooterState) => void

function source() {
  const heard: { footers: FooterListener; state: StateListener } = {
    footers: () => {},
    state: () => {},
  }
  const stops = [vi.fn(), vi.fn()]
  const onFooters = (listener: FooterListener) => {
    heard.footers = listener
    return stops[0]!
  }
  const onState = (listener: StateListener) => {
    heard.state = listener
    return stops[1]!
  }
  const client = {
    newThreadFooters: () => [footer],
    onNewThreadFooters: onFooters,
    newThreadFooterState: () => waiting,
    onNewThreadFooterState: onState,
    retryNewThreadFooter: vi.fn(),
  }
  return { heard, stops, client }
}

describe('followFooterFeed', () => {
  it('holds what the shell already told, follows what it tells next, and asks for a retry', () => {
    const { client, heard } = source()
    const stop = followFooterFeed(client)
    expect(useFooterFeed.getState()).toMatchObject({ footers: [footer], state: waiting })

    heard.footers([])
    heard.state({ waiting: [], didNotAnswer: [{ extensionId: 'git', name: 'Git' }] })
    expect(useFooterFeed.getState().footers).toEqual([])
    expect(useFooterFeed.getState().state.didNotAnswer).toHaveLength(1)

    useFooterFeed.getState().retry()
    expect(client.retryNewThreadFooter).toHaveBeenCalledOnce()
    stop()
  })

  it('stops listening and empties the feed when it is stopped', () => {
    const { client, stops } = source()
    followFooterFeed(client)()
    stops.forEach((listener) => expect(listener).toHaveBeenCalledOnce())
    expect(useFooterFeed.getState()).toMatchObject({
      footers: [],
      state: { waiting: [], didNotAnswer: [] },
    })
  })
})
