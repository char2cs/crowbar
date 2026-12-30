import { onTestFinished } from 'vitest'
import { followFlowFeed } from '@/features/agent/composer/flow/flow-feed'
import type { SlotFlow } from '@/sdk/slot/slot-flow'

type Described = SlotFlow | null | undefined

export function flowSource(first: Described) {
  let held = first
  const listeners = new Set<(flow: Described) => void>()
  const push = (flow: Described) => {
    held = flow
    listeners.forEach((listener) => listener(flow))
  }
  const client = {
    newThreadFlow: () => held,
    onNewThreadFlow: (listener: (flow: Described) => void) => {
      listeners.add(listener)
      return () => void listeners.delete(listener)
    },
  }
  return { client, push }
}

export function pushedFlow(first: Described) {
  const source = flowSource(first)
  onTestFinished(followFlowFeed(source.client))
  return source.push
}
