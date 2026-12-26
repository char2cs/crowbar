type EvictionListener = (wsId: string) => void

class WorkspaceEvictionRequests {
  private readonly listeners = new Set<EvictionListener>()

  readonly request = (wsId: string): void => {
    for (const listener of this.listeners) listener(wsId)
  }

  readonly subscribe = (listener: EvictionListener): (() => void) => {
    this.listeners.add(listener)
    return () => this.drop(listener)
  }

  private drop(listener: EvictionListener): void {
    this.listeners.delete(listener)
  }
}

function createWorkspaceEvictionRequests(): WorkspaceEvictionRequests {
  return new WorkspaceEvictionRequests()
}

export const { request: requestWorkspaceEviction, subscribe: subscribeWorkspaceEviction } =
  createWorkspaceEvictionRequests()
