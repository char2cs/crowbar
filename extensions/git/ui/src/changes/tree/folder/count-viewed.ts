import { isViewed } from '@/viewed/file-signature'
import type { ViewedMarks } from '@/viewed/viewed-marks'
import type { ChangedFolder } from './changed-folder'

type ViewedCounts = ReadonlyMap<ChangedFolder, number>

export function countViewed(root: ChangedFolder, marks: ViewedMarks): ViewedCounts {
  const counts = new Map<ChangedFolder, number>()
  const count = (folder: ChangedFolder): number => {
    const own = folder.files.filter(({ file }) => isViewed(marks, file)).length
    const total = folder.folders.reduce((sum, below) => sum + count(below), own)
    counts.set(folder, total)
    return total
  }
  count(root)
  return counts
}
