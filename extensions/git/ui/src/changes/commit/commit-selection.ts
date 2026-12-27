import type { ListedFile } from '@/listing/listed-file'

interface CommitSelection {
  paths: string[]
  skipped: string[]
}

export function countChosen(files: readonly ListedFile[], skipped: ReadonlySet<string>): number {
  return files.filter((file) => !skipped.has(file.path)).length
}

export function commitSelection(
  files: readonly ListedFile[],
  skipped: ReadonlySet<string>,
): CommitSelection {
  const listed = new Set(files.map((file) => file.path))
  const namesOf = ({ path, oldPath = path }: ListedFile) =>
    listed.has(oldPath) ? [path] : [path, oldPath]
  return {
    paths: files.filter((file) => !skipped.has(file.path)).flatMap(namesOf),
    skipped: files.filter((file) => skipped.has(file.path)).flatMap(namesOf),
  }
}
