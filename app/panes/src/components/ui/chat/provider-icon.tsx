import DOMPurify, { type DOMPurify as Purifier } from 'dompurify'
import { createStore } from 'zustand'
import { cn } from '@/lib/styling/class-names'

interface ProviderIconProps {
  svg: string
  className?: string
}

const SVG_NS = 'http://www.w3.org/2000/svg'

const ALLOWED_TAGS = [
  'svg',
  'g',
  'path',
  'circle',
  'ellipse',
  'line',
  'polyline',
  'polygon',
  'rect',
  'text',
  'tspan',
  'defs',
  'linearGradient',
  'radialGradient',
  'stop',
  'clipPath',
  'mask',
  'title',
  'desc',
]

const FORBID_TAGS = [
  'script',
  'foreignObject',
  'use',
  'animate',
  'set',
  'animateMotion',
  'animateTransform',
  'image',
  'iframe',
  'object',
  'style',
  'a',
  'switch',
]

const ALLOWED_ATTR = [
  'xmlns',
  'xmlns:xlink',
  'version',
  'id',
  'viewBox',
  'preserveAspectRatio',
  'width',
  'height',
  'x',
  'y',
  'x1',
  'y1',
  'x2',
  'y2',
  'cx',
  'cy',
  'r',
  'rx',
  'ry',
  'fx',
  'fy',
  'd',
  'points',
  'pathLength',
  'transform',
  'opacity',
  'color',
  'fill',
  'fill-opacity',
  'fill-rule',
  'clip-rule',
  'clip-path',
  'mask',
  'stroke',
  'stroke-width',
  'stroke-linecap',
  'stroke-linejoin',
  'stroke-miterlimit',
  'stroke-dasharray',
  'stroke-dashoffset',
  'stroke-opacity',
  'vector-effect',
  'shape-rendering',
  'offset',
  'stop-color',
  'stop-opacity',
  'gradientUnits',
  'gradientTransform',
  'spreadMethod',
  'clipPathUnits',
  'maskUnits',
  'maskContentUnits',
  'href',
  'xlink:href',
  'font-family',
  'font-size',
  'font-weight',
  'text-anchor',
  'dx',
  'dy',
  'role',
  'aria-hidden',
  'aria-label',
  'focusable',
]

const EXTERNAL_URL_REFERENCE = /url\(\s*['"]?\s*(?!#)/i

function stripUnsafeAttributes(node: Element) {
  for (const attribute of Array.from(node.attributes)) {
    const name = attribute.localName.toLowerCase()
    const value = attribute.value.trim()
    const offDocument =
      name === 'href' ? !value.startsWith('#') : EXTERNAL_URL_REFERENCE.test(value)
    if (name.startsWith('on') || offDocument) node.removeAttributeNode(attribute)
  }
}

class IconPurifier {
  private purifier: Purifier | null = null

  get(): Purifier {
    if (this.purifier) return this.purifier

    const created = DOMPurify(window)
    created.addHook('afterSanitizeAttributes', stripUnsafeAttributes)
    this.purifier = created

    return created
  }
}

const iconPurifier = new IconPurifier()

const SANITIZE_CONFIG = {
  ALLOWED_TAGS,
  ALLOWED_ATTR,
  FORBID_TAGS,
  FORBID_ATTR: ['style', 'class'],
  RETURN_DOM_FRAGMENT: true as const,
}

function sanitizeIcon(svg: string): string {
  try {
    const fragment = iconPurifier.get().sanitize(svg, SANITIZE_CONFIG)
    const root = Array.from(fragment.children).find(
      (element) => element.localName === 'svg' && element.namespaceURI === SVG_NS,
    )
    return root?.outerHTML ?? ''
  } catch {
    return ''
  }
}

const CACHE_LIMIT = 64
const sanitized = createStore<{ icons: Readonly<Record<string, string>> }>()(() => ({ icons: {} }))

function withIcon(icons: Readonly<Record<string, string>>, svg: string, clean: string) {
  const kept = Object.entries(icons)
  const room = kept.length >= CACHE_LIMIT ? kept.slice(1) : kept
  return Object.fromEntries([...room, [svg, clean]])
}

function sanitizedIcon(svg: string): string {
  const { icons } = sanitized.getState()
  if (Object.hasOwn(icons, svg)) return icons[svg]
  const clean = svg ? sanitizeIcon(svg) : ''
  sanitized.setState({ icons: withIcon(icons, svg, clean) })
  return clean
}

export function ProviderIcon({ svg, className }: ProviderIconProps) {
  return (
    <span
      aria-hidden="true"
      data-provider-icon=""
      className={cn(
        'inline-flex size-3.5 shrink-0 items-center justify-center [&>svg]:size-full',
        className,
      )}
      dangerouslySetInnerHTML={{ __html: sanitizedIcon(svg) }}
    />
  )
}
