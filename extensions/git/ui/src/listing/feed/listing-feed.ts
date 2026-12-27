import type { FilePage } from '@/listing/file-page'
import type { FilePosition } from '@/listing/file-position'
import type { ListedFile } from '@/listing/listed-file'
import type { Listing } from './listing'

export const NO_LISTING: Listing = { files: [], loaded: false, complete: false, failed: false }

type ReadPage = (from: FilePosition | null) => Promise<FilePage>

export class ListingFeed {
  private shown = NO_LISTING
  private reading = false
  private outdated = false
  private stopped = false

  constructor(
    private readonly readPage: ReadPage,
    private readonly show: (listing: Listing) => void,
  ) {}

  refresh(): void {
    if (this.reading) {
      this.outdated = true
      return
    }
    void this.read()
  }

  stop(): void {
    this.stopped = true
  }

  private async read(): Promise<void> {
    this.reading = true
    this.outdated = false
    if (this.shown.failed) this.publish({ ...this.shown, failed: false })
    try {
      await this.readFrom(null, [], new Set())
    } catch {
      this.publish({ ...this.shown, failed: true })
    }
    this.reading = false
    if (this.outdated && !this.stopped) await this.read()
  }

  private async readFrom(
    from: FilePosition | null,
    before: readonly ListedFile[],
    deleted: Set<string>,
  ): Promise<void> {
    const page = await this.readPage(from)
    if (this.stopped) return
    const files = [...before, ...page.files.filter((file) => isListedOnce(file, deleted))]
    const complete = page.next === null
    if (complete || this.growsWith(files)) {
      this.publish({ files, loaded: true, complete, failed: false })
    }
    if (page.next !== null) await this.readFrom(page.next, files, deleted)
  }

  private growsWith(files: readonly ListedFile[]): boolean {
    return !this.shown.complete && files.length >= this.shown.files.length
  }

  private publish(listing: Listing): void {
    if (this.stopped) return
    this.shown = listing
    this.show(listing)
  }
}

function isListedOnce(file: ListedFile, deleted: Set<string>): boolean {
  if (file.status === 'deleted') deleted.add(file.path)
  return file.status !== 'untracked' || !deleted.has(file.path)
}
