export function conflictNote(parent: string | null): string {
  return `Conflicts with ${parent ?? 'the parent'} — resolve them first.`
}
