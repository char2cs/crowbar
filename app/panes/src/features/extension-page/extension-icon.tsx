import type { CSSProperties } from 'react'
import {
  ChatsCircleIcon,
  FolderIcon,
  PuzzlePieceIcon,
  TreeStructureIcon,
} from '@phosphor-icons/react'
import { NAMED_ICONS } from '@/components/ui/decoration/named-icons'
import { cn } from '@/lib/styling/class-names'

const ICONS = {
  ...NAMED_ICONS,
  chat: ChatsCircleIcon,
  folder: FolderIcon,
  'tree-structure': TreeStructureIcon,
}

const ICON_NAME = /^[a-z0-9-]+$/
const SVG_OPENING = '<svg'
const SVG_NAMESPACE = 'xmlns="http://www.w3.org/2000/svg"'
const OWN_NAMESPACE = /<svg[^>]*\sxmlns=/

function pictureOf(svg: string): string {
  const drawable = OWN_NAMESPACE.test(svg)
    ? svg
    : svg.replace(SVG_OPENING, `${SVG_OPENING} ${SVG_NAMESPACE}`)
  return `url("data:image/svg+xml,${encodeURIComponent(drawable)}")`
}

function SvgMask({ svg, className }: { svg: string; className?: string }) {
  return (
    <span
      aria-hidden
      className={cn(
        'inline-block bg-current [mask:var(--icon)_center/contain_no-repeat]',
        className,
      )}
      style={{ '--icon': pictureOf(svg) } as CSSProperties}
    />
  )
}

function NamedIcon({ name, className }: { name: string; className?: string }) {
  const known = Object.hasOwn(ICONS, name)
  const Glyph = known ? ICONS[name as keyof typeof ICONS] : PuzzlePieceIcon
  return <Glyph aria-hidden data-icon={known ? name : 'unknown'} className={className} />
}

export function ExtensionIcon({ icon, className }: { icon: string; className?: string }) {
  if (icon.includes(SVG_OPENING)) return <SvgMask svg={icon} className={className} />
  if (ICON_NAME.test(icon)) return <NamedIcon name={icon} className={className} />
  return (
    <span aria-hidden className={className}>
      {icon}
    </span>
  )
}
