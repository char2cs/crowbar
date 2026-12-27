export interface DiffTarget {
  path: string
  oldPath?: string
}

export function nameArgs({ path, oldPath }: DiffTarget): DiffTarget {
  return oldPath && oldPath !== path ? { path, oldPath } : { path }
}
