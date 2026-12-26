import {
  destroyWorkspaceStore,
  getOrCreateWorkspaceStore,
  setActiveWorkspaceId,
} from '../stores/registry/workspace-store-registry'
import { planRetention } from './keep-alive-policy'
import type { RetentionInputs } from '@/features/workspace/types/retention/retention-inputs'

const NO_INPUTS: RetentionInputs = {
  active: null,
  existing: new Set(),
  paneIds: [],
  viewIds: new Set(),
}

export class WorkspaceRetainer {
  private readonly retained = new Set<string>()
  private pendingDestroy: string[] = []
  private inputs = NO_INPUTS
  private mounted: string[] = []
  private readonly listeners = new Set<() => void>()

  subscribe = (listener: () => void) => {
    this.listeners.add(listener)
    return () => {
      this.listeners.delete(listener)
    }
  }

  mountedIds = () => this.mounted

  observe(inputs: RetentionInputs) {
    this.inputs = inputs
  }

  isRetained(wsId: string) {
    return this.retained.has(wsId)
  }

  reconcile() {
    const { active, paneIds } = this.inputs
    if (active) this.retained.add(active)
    for (const id of paneIds) this.retained.add(id)
    this.dropMissing()
    const plan = planRetention(this.entries(), active)
    for (const id of plan.evict) this.evict(id)
    setActiveWorkspaceId(active)
    for (const id of plan.retain) getOrCreateWorkspaceStore(id)
    this.mounted = plan.retain
    this.listeners.forEach((listener) => listener())
  }

  evictRequested(wsId: string) {
    if (wsId === this.inputs.active) return false
    if (!this.retained.has(wsId)) return false
    this.evict(wsId)
    return true
  }

  destroyPending() {
    const batch = this.pendingDestroy
    this.pendingDestroy = []
    for (const id of batch) this.destroyUnlessRetained(id)
  }

  teardown() {
    const doomed = new Set([...this.retained, ...this.pendingDestroy])
    this.retained.clear()
    this.pendingDestroy = []
    setActiveWorkspaceId(null)
    for (const id of doomed) destroyWorkspaceStore(id)
  }

  private entries() {
    const { paneIds, viewIds } = this.inputs
    const paneSet = new Set(paneIds)
    return [...this.retained].map((wsId) => ({
      wsId,
      hasViewChat: viewIds.has(wsId) || paneSet.has(wsId),
    }))
  }

  private dropMissing() {
    const { active, existing } = this.inputs
    if (existing.size === 0) return
    for (const id of [...this.retained]) {
      if (id !== active && !existing.has(id)) this.evict(id)
    }
  }

  private evict(wsId: string) {
    this.retained.delete(wsId)
    this.pendingDestroy.push(wsId)
  }

  private destroyUnlessRetained(wsId: string) {
    if (!this.retained.has(wsId)) destroyWorkspaceStore(wsId)
  }
}
