import type { ListedFile } from '@/listing/listed-file'

export function listed(path: string, over: Partial<ListedFile> = {}): ListedFile {
  return {
    path,
    status: 'modified',
    additions: 1,
    deletions: 0,
    hunks: [],
    isPartial: false,
    isBinary: false,
    ...over,
  }
}
