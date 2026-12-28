import { useMemo } from 'react'
import type { ListedFile } from '@/listing/listed-file'
import type { Listing } from '@/listing/feed/listing'
import type { BranchStats } from './branch-stats'

function totalOf(files: readonly ListedFile[], key: 'additions' | 'deletions'): number {
  return files.reduce((sum, file) => sum + Math.max(file[key], 0), 0)
}

export function useBranchStats({ files, loaded, complete }: Listing): BranchStats | undefined {
  return useMemo(() => {
    if (!loaded) return undefined
    if (!complete) return { files: `${files.length}+` }
    const lines = { additions: totalOf(files, 'additions'), deletions: totalOf(files, 'deletions') }
    return { files: String(files.length), lines }
  }, [files, loaded, complete])
}
