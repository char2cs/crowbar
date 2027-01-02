export interface HostSources {
  hostIds(): string[]
  hasPairedRemote(): boolean
  hasLocalDaemon(): boolean
  statusOf(hostId: string): string | undefined
  subscribeHosts(onChange: () => void): () => void
  subscribeStatuses(onChange: () => void): () => void
  recalledThread(threadId: string): { hostId: string; spaceId: string } | null
}

class HostSourcesSlot {
  private sources: HostSources | null = null

  register(sources: HostSources): void {
    this.sources = sources
  }

  current(): HostSources {
    if (this.sources === null) throw new Error('host sources are not registered')
    return this.sources
  }
}

const slot = new HostSourcesSlot()

export const registerHostSources = (sources: HostSources): void => slot.register(sources)

export const hostSources = (): HostSources => slot.current()
