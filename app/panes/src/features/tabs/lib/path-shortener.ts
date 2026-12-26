import { workspaceLabel } from '@/lib/workspace/workspace-label'
import type { PaneContent } from '@/features/panes/types/content/pane-content'
import { isVirtualContent } from '@/features/panes/types/content/pane-content'

function getPathSegments(filePath: string): string[] {
  const normalized = filePath.replace(/\\/g, '/')
  const parts = normalized.split('/')
  return parts.slice(0, -1)
}

function getFileName(filePath: string): string {
  const normalized = filePath.replace(/\\/g, '/')
  const parts = normalized.split('/')
  return parts[parts.length - 1] || ''
}

function labelFor(fileName: string, segments: string[]): string {
  return segments.length > 0 ? `../${segments.join('/')}/${fileName}` : fileName
}

function distinctPathLabels(paths: string[], fileName: string): Map<string, string> {
  const segmentsOf = new Map(paths.map((path) => [path, getPathSegments(path)] as const))
  const labelAt = (needed: number) =>
    new Map(
      [...segmentsOf].map(([path, segments]) => [
        path,
        labelFor(fileName, needed === 0 ? segments : segments.slice(-needed)),
      ]),
    )
  if (paths.length === 1) return new Map([[paths[0] ?? '', fileName]])

  const deepest = Math.max(...[...segmentsOf.values()].map((segments) => segments.length))
  for (let needed = 1; needed <= deepest; needed++) {
    const tails = new Set([...segmentsOf.values()].map((s) => s.slice(-needed).join('/')))
    if (tails.size === paths.length) return labelAt(needed)
  }
  return labelAt(0)
}

function groupByFileName(buffers: PaneContent[]): Map<string, PaneContent[]> {
  const groups = new Map<string, PaneContent[]>()
  for (const buffer of buffers) {
    const fileName = getFileName(buffer.path ?? '')
    groups.set(fileName, [...(groups.get(fileName) ?? []), buffer])
  }
  return groups
}

function displayNamesOfGroup(fileName: string, group: PaneContent[]): Array<[string, string]> {
  const paths = [...new Set(group.map((b) => b.path ?? ''))]
  const labels = distinctPathLabels(paths, fileName)
  return group.map((buffer) => {
    const label = labels.get(buffer.path ?? '') ?? fileName
    const twin = group.some(
      (other) => other.path === buffer.path && other.workspaceId !== buffer.workspaceId,
    )
    return [buffer.id, twin ? `${label} (${workspaceLabel(buffer.workspaceId)})` : label]
  })
}

export function calculateDisplayNames(buffers: PaneContent[]): Map<string, string> {
  const regularBuffers = buffers.filter(
    (b) => !isVirtualContent(b) && b.path !== 'extensions://marketplace',
  )
  const named = [...groupByFileName(regularBuffers)].flatMap(([fileName, group]) =>
    displayNamesOfGroup(fileName, group),
  )
  const displayNames = new Map(named)
  for (const buffer of buffers) {
    if (!displayNames.has(buffer.id)) displayNames.set(buffer.id, buffer.name)
  }
  return displayNames
}
