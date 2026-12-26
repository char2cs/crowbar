import type { PromptStash } from '@/features/agent/composer/draft/stash/prompt-stash'

interface Snapshot {
  raw: string | null
  items: PromptStash[]
}

export class StashRegistry {
  private readonly listeners = new Set<() => void>()
  private readonly snapshots = new Map<string, Snapshot>()

  subscribe(listener: () => void): () => void {
    this.listeners.add(listener)
    return () => this.listeners.delete(listener)
  }

  notify(): void {
    for (const listener of this.listeners) listener()
  }

  snapshot(key: string, raw: string | null, load: () => PromptStash[]): PromptStash[] {
    const cached = this.snapshots.get(key)
    if (cached?.raw === raw) return cached.items
    const items = load()
    this.snapshots.set(key, { raw, items })
    return items
  }
}
