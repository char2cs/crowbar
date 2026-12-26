import { create } from 'zustand'
import type { PaneClient } from '@/sdk/pane/pane-client'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'
import type { SlotFooterState } from '@/sdk/slot/footer/slot-footer-state'

type FooterSource = Pick<
  PaneClient,
  | 'newThreadFooters'
  | 'onNewThreadFooters'
  | 'newThreadFooterState'
  | 'onNewThreadFooterState'
  | 'retryNewThreadFooter'
>

interface FooterFeed {
  footers: SlotFooter[]
  state: SlotFooterState
  retry: () => void
}

const SETTLED: SlotFooterState = { waiting: [], didNotAnswer: [] }

function idle(): FooterFeed {
  return { footers: [], state: SETTLED, retry: () => undefined }
}

export const useFooterFeed = create<FooterFeed>()(idle)

export function followFooterFeed(client: FooterSource): () => void {
  const retry = () => client.retryNewThreadFooter()
  useFooterFeed.setState({
    footers: client.newThreadFooters(),
    state: client.newThreadFooterState(),
    retry,
  })
  const stops = [
    client.onNewThreadFooters((footers) => useFooterFeed.setState({ footers })),
    client.onNewThreadFooterState((state) => useFooterFeed.setState({ state })),
  ]
  return () => {
    stops.forEach((stop) => stop())
    useFooterFeed.setState(idle())
  }
}
