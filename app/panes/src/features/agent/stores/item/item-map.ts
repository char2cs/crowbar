import type { TranscriptItem } from '@/features/agent/stores/item/transcript-item'

const BUCKETS = 64
const HASH_MULTIPLIER = 31
type Bucket = Map<string, TranscriptItem>

function bucketOf(id: string): number {
  const hash = id
    .split('')
    .reduce((acc, char) => (Math.imul(acc, HASH_MULTIPLIER) + char.charCodeAt(0)) | 0, 0)
  return (hash >>> 0) % BUCKETS
}

function bucketAt(buckets: readonly Bucket[], at: number): Bucket {
  return buckets[at] ?? new Map()
}

export class ItemMap {
  static readonly empty = new ItemMap(Array.from({ length: BUCKETS }, () => new Map()))

  private constructor(private readonly buckets: readonly Bucket[]) {}

  get = (id: string) => bucketAt(this.buckets, bucketOf(id)).get(id)
  has = (id: string) => bucketAt(this.buckets, bucketOf(id)).has(id)

  all(): TranscriptItem[] {
    return this.buckets.flatMap((bucket) => [...bucket.values()])
  }

  static of(items: readonly TranscriptItem[]): ItemMap {
    const draft = ItemMap.empty.edit()
    for (const item of items) draft.set(item)
    return draft.finish()
  }

  edit() {
    let buckets: Bucket[] | null = null
    let finished: ItemMap | null = null
    const owned = new Set<number>()
    const read = (at: number) => bucketAt(buckets ?? this.buckets, at)
    const writable = (at: number) => {
      buckets ??= [...this.buckets]
      if (owned.has(at)) return bucketAt(buckets, at)
      owned.add(at)
      const copy = new Map(buckets[at])
      buckets[at] = copy
      return copy
    }
    const remove = (id: string) => {
      if (read(bucketOf(id)).has(id)) writable(bucketOf(id)).delete(id)
    }
    return {
      get: (id: string) => read(bucketOf(id)).get(id),
      set: (item: TranscriptItem) => void writable(bucketOf(item.id)).set(item.id, item),
      delete: remove,
      finish: (): ItemMap => (buckets ? (finished ??= new ItemMap(buckets)) : this),
    }
  }
}
