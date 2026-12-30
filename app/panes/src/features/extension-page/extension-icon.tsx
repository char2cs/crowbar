import { createContext, useContext, useEffect, useState, type CSSProperties } from 'react'
import { PuzzlePieceIcon, type Icon, type IconWeight } from '@phosphor-icons/react'
import { cn } from '@/lib/styling/class-names'

interface LoadedIcon {
  Glyph: Icon
  weight: IconWeight
}

type Load = (name: string) => Promise<LoadedIcon | null>

const UNKNOWN: LoadedIcon = { Glyph: PuzzlePieceIcon, weight: 'regular' }
const loadNothing: Load = () => Promise.resolve(null)

export const IconLoader = createContext<Load>(loadNothing)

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

function useNamedIcon(name: string) {
  const load = useContext(IconLoader)
  const [held, setHeld] = useState<{ icon: LoadedIcon | null }>()
  useEffect(() => {
    void load(name).then(
      (icon) => setHeld({ icon }),
      () => setHeld({ icon: null }),
    )
  }, [load, name])
  return held
}

function NamedIcon({ name, className }: { name: string; className?: string }) {
  const held = useNamedIcon(name)
  if (!held) return <span aria-hidden className={cn('inline-block', className)} />
  const { Glyph, weight } = held.icon ?? UNKNOWN
  const shown = held.icon ? name : 'unknown'
  return <Glyph aria-hidden data-icon={shown} weight={weight} className={className} />
}

export function ExtensionIcon({ icon, className }: { icon: string; className?: string }) {
  if (icon.includes(SVG_OPENING)) return <SvgMask svg={icon} className={className} />
  if (ICON_NAME.test(icon)) return <NamedIcon key={icon} name={icon} className={className} />
  return (
    <span aria-hidden className={className}>
      {icon}
    </span>
  )
}
