import type { ListedFile } from '@/listing/listed-file'

export function phoneRows(
  changed: readonly ListedFile[],
  uncommitted: readonly ListedFile[],
): readonly ListedFile[] {
  const listed = new Set(changed.map((file) => file.path))
  const more = uncommitted.filter((file) => !listed.has(file.path))
  return more.length === 0 ? changed : [...changed, ...more]
}
