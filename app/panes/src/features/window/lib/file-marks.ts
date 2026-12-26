import type { SpaceDecorations } from '@/core/entities/extension/space-decorations'
import type { NativeFilesEntry } from '@/features/window/native-chrome/screen/native-files-entry'

type FileTargets = NonNullable<SpaceDecorations['file']>
type FileMark = Pick<NativeFilesEntry, 'git' | 'ignored'>

interface Badge {
  text?: string
  icon?: string
  tone: string
}

const BADGE_SURFACE = 'row.badges'
const IGNORED_TONE = 'muted'

const isMarked = ({ text, icon }: Badge) => Boolean(text || icon)
const isIgnored = (badge: Badge) => !isMarked(badge) && badge.tone === IGNORED_TONE

function ancestorsOf(path: string): string[] {
  const parts = path.split('/')
  return parts.slice(1).map((_, at) => parts.slice(0, parts.length - 1 - at).join('/'))
}

class OwnerBadges {
  private readonly beneath = new Set<string>()

  constructor(private readonly held = new Map<string, Badge[]>()) {}

  add(path: string, badge: Badge): void {
    this.held.set(path, [...(this.held.get(path) ?? []), badge])
    if (isMarked(badge)) ancestorsOf(path).forEach((above) => this.beneath.add(above))
  }

  resolve(path: string): Badge[] {
    const own = this.held.get(path)
    if (own) return own
    const above = ancestorsOf(path)
    const whole = above.filter((parent) => !this.beneath.has(parent))
    return this.nearest(above, isIgnored) ?? this.nearest(whole, isMarked) ?? []
  }

  private nearest(paths: string[], keep: (badge: Badge) => boolean): Badge[] | undefined {
    const found = paths.find((path) => this.held.get(path)?.some(keep))
    return found === undefined ? undefined : this.held.get(found)
  }
}

function relativeTo(root: string, target: string): string | null {
  const prefix = `${root}/`
  if (target.startsWith(prefix)) return target.slice(prefix.length)
  return target.startsWith('/') ? null : target
}

function badgesAt(files: FileTargets, root: string) {
  return Object.entries(files).flatMap(([target, decorations]) => {
    const path = relativeTo(root, target)
    return path === null ? [] : decorations.map((decoration) => ({ path, ...decoration }))
  })
}

function badgesByOwner(files: FileTargets, root: string): Map<string, OwnerBadges> {
  const owners = new Map<string, OwnerBadges>()
  for (const { path, owner, surface, kind, data } of badgesAt(files, root)) {
    const isBadge = surface === BADGE_SURFACE && kind === 'badge'
    if (!isBadge || !data) continue
    const badges = owners.get(owner) ?? new OwnerBadges()
    owners.set(owner, badges)
    badges.add(path, data as Badge)
  }
  return owners
}

export function fileMarks(
  files: FileTargets | undefined,
  { root, owners }: { root: string; owners: readonly string[] },
): (path: string) => FileMark {
  const place = (owner: string) => (owners.includes(owner) ? owners.indexOf(owner) : owners.length)
  const ordered = [...badgesByOwner(files ?? {}, root)]
    .sort(([a], [b]) => place(a) - place(b))
    .map(([, badges]) => badges)
  return (path) => {
    const badges = ordered.flatMap((owner) => owner.resolve(path))
    const lettered = badges.find((badge) => badge.text)
    if (lettered?.text) return { git: { letter: lettered.text, tone: lettered.tone } }
    return badges.length === 1 && isIgnored(badges[0]) ? { ignored: true } : {}
  }
}
