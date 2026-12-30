import { create, useStore } from 'zustand'
import type { DraftTarget } from '@/entries/document/draft-target'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { PaneClient } from '@/sdk/pane/pane-client'
import type { SlotFlow } from '@/sdk/slot/slot-flow'

type FlowSource = Pick<PaneClient, 'newThreadFlow' | 'onNewThreadFlow'>

interface FlowFeed {
  flow: SlotFlow | null
}

const useFlowFeed = create<FlowFeed>()(() => ({ flow: null }))

export function followFlowFeed(client: FlowSource): () => void {
  useFlowFeed.setState({ flow: client.newThreadFlow() })
  const stop = client.onNewThreadFlow((flow) => useFlowFeed.setState({ flow }))
  return () => {
    stop()
    useFlowFeed.setState({ flow: null })
  }
}

export function useBoxFlow(paneId: string): SlotFlow | null {
  const named = useStore(windowPaneStore, (state) => state.panes[paneId]?.draft?.flow)
  const flow = useFlowFeed((feed) => feed.flow)
  return named ? flow : null
}

export function flowSubmits(draft: DraftTarget): boolean {
  return Boolean(draft.flow && useFlowFeed.getState().flow?.submits)
}
