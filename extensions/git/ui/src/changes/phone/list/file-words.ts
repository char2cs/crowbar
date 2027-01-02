import type { ListedFile } from '@/listing/listed-file'

interface Place {
  name: string
  folder: string
}

interface About {
  threads: number
  viewed: boolean
}

const LAST_SEGMENT = /^(.*)\/([^/]+\/?)$/

export function placeOf(path: string): Place {
  const found = LAST_SEGMENT.exec(path)
  return found ? { folder: found[1], name: found[2] } : { folder: '', name: path }
}

function happenedTo({ status, oldPath }: ListedFile): string {
  if (status === 'renamed') return `renamed from ${oldPath}`
  if (status === 'deleted') return 'deleted'
  return status === 'modified' ? '' : 'new'
}

function linesOf({ additions, deletions }: ListedFile): string[] {
  const added = additions > 0 ? `${additions} ${additions === 1 ? 'line' : 'lines'} added` : ''
  const noun = additions > 0 ? '' : deletions === 1 ? ' line' : ' lines'
  const removed = deletions > 0 ? `${deletions}${noun} removed` : ''
  return [added, removed]
}

export function sentenceOf(file: ListedFile, { threads, viewed }: About): string {
  const { name, folder } = placeOf(file.path)
  const comments = threads > 0 ? `${threads} ${threads === 1 ? 'comment' : 'comments'}` : ''
  const seen = viewed ? 'viewed' : ''
  const under = folder && `in ${folder}`
  const parts = [name, under, happenedTo(file), ...linesOf(file), comments, seen]
  return parts.filter(Boolean).join(', ')
}
