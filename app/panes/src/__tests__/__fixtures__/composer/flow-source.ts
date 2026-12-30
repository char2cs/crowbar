import { onTestFinished } from 'vitest'
import { followFlowFeed } from '@/features/agent/composer/flow/flow-feed'
import type { SlotFlow } from '@/sdk/slot/slot-flow'

export function flowSource(first: SlotFlow | null) {
  let held = first
  const listeners = new Set<(flow: SlotFlow | null) => void>()
  const push = (flow: SlotFlow | null) => {
    held = flow
    listeners.forEach((listener) => listener(flow))
  }
  const client = {
    newThreadFlow: () => held,
    onNewThreadFlow: (listener: (flow: SlotFlow | null) => void) => {
      listeners.add(listener)
      return () => void listeners.delete(listener)
    },
  }
  return { client, push }
}

export function pushedFlow(first: SlotFlow | null) {
  const source = flowSource(first)
  onTestFinished(followFlowFeed(source.client))
  return source.push
}
