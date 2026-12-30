import { create, useStore } from 'zustand'
import type { DraftTarget } from '@/entries/document/draft-target'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { FlowName } from '@/sdk/host/flow-name'
import type { PaneClient } from '@/sdk/pane/pane-client'
import type { SlotFlow } from '@/sdk/slot/slot-flow'

type FlowSource = Pick<PaneClient, 'newThreadFlow' | 'onNewThreadFlow'>

interface FlowFeed {
  flow: SlotFlow | null | undefined
}

const useFlowFeed = create<FlowFeed>()(() => ({ flow: undefined }))

export function followFlowFeed(client: FlowSource): () => void {
  useFlowFeed.setState({ flow: client.newThreadFlow() })
  const stop = client.onNewThreadFlow((flow) => useFlowFeed.setState({ flow }))
  return () => {
    stop()
    useFlowFeed.setState({ flow: undefined })
  }
}

function boxOf(asked: FlowName | undefined, told: FlowFeed['flow']) {
  const named = asked !== undefined
  const flow = named ? (told ?? null) : null
  return {
    flow,
    missing: named && !flow,
    gone: named && told === null,
    fields: !named || flow?.submits === false,
  }
}

export function useBoxFlow(paneId: string) {
  const asked = useStore(windowPaneStore, (state) => state.panes[paneId]?.draft?.flow)
  const told = useFlowFeed((feed) => feed.flow)
  return boxOf(asked, told)
}

export function takesFields(draft: DraftTarget): boolean {
  return boxOf(draft.flow, useFlowFeed.getState().flow).fields
}
