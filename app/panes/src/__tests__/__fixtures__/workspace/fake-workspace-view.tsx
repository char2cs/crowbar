import { createElement, useEffect, useLayoutEffect } from 'react'
import {
  events,
  hydrateSpy,
  rendering,
} from '@/__tests__/__fixtures__/workspace/workspace-host-world'

function stopRendering() {
  rendering.current = false
}

function trackUnmount(wsId: string) {
  hydrateSpy(wsId)
  return () => void events.push(`unmount:${wsId}`)
}

export function FakeWorkspaceView({ wsId, active }: { wsId: string; active: boolean }) {
  rendering.current = true
  useLayoutEffect(stopRendering)
  useEffect(() => trackUnmount(wsId), [wsId])
  return createElement('div', { 'data-testid': `wsview-${wsId}`, 'data-active': String(active) })
}
