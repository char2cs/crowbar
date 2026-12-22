import { useContext, useEffect } from 'react'
import { WorkspaceStoreContext } from '@/features/workspace/stores/registry/workspace-context'
import {
  ambientSeen,
  layoutMounts,
  type FakeStore,
} from '@/__tests__/__fixtures__/workspace/workspace-host-world'

function countLayoutMount() {
  layoutMounts.current++
}

export function FakeWorkspaceLayoutRoot() {
  const ambient = useContext(WorkspaceStoreContext) as FakeStore | null
  ambientSeen.push(ambient?.wsId)
  useEffect(countLayoutMount, [])
  return null
}
