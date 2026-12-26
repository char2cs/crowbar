export interface FlickerStrip {
  markup: string
  frames: number
  duration: string
}

const ROOT = /^\s*<svg\b([^>]*)>([\s\S]*)<\/svg>\s*$/
const CIRCLE = /<circle\b([^>]*?)(?:\/>|>([\s\S]*?)<\/circle>)/g
const ANIMATE = /<animate\b([^>]*?)\/?>/
const ATTR = /([a-zA-Z:-]+)\s*=\s*"([^"]*)"/g
const VIEWBOX_PARTS = 4
const CX = 'cx'
const FILL_OPACITY = 'fill-opacity'
const SIZE_ATTRS = ['width', 'height']

type Attrs = [name: string, value: string][]

interface Dot {
  attrs: Attrs
  cx: number
  values: string[] | null
  duration?: string
}

interface Timeline {
  dots: Dot[]
  frames: number
  duration: string
}

interface ViewBox {
  minX: number
  minY: number
  width: number
  height: number
}

const attrsOf = (source: string): Attrs =>
  Array.from(source.matchAll(ATTR), ([, name, value]): [string, string] => [name, value])

const get = (attrs: Attrs, name: string) => attrs.find(([n]) => n === name)?.[1]

const COORDINATE_DECIMALS = 4

const num = (n: number) => String(Number(n.toFixed(COORDINATE_DECIMALS)))

const escapeAttr = (value: string) =>
  value.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/"/g, '&quot;')

const serialize = (attrs: Attrs) =>
  attrs.map(([name, value]) => ` ${name}="${escapeAttr(value)}"`).join('')

const withAttr = (attrs: Attrs, name: string, value: string): Attrs => [
  ...attrs.filter(([n]) => n !== name),
  [name, value],
]

function parseViewBox(rootAttrs: Attrs): ViewBox | null {
  const parts = get(rootAttrs, 'viewBox')
    ?.trim()
    .split(/[\s,]+/)
    .map(Number)
  const isValid = parts?.length === VIEWBOX_PARTS && parts.every(Number.isFinite)
  if (!parts || !isValid) return null

  const [minX, minY, width, height] = parts
  if (width <= 0 || height <= 0) return null

  return { minX, minY, width, height }
}

function isDiscreteFlicker(animate: Attrs) {
  return (
    get(animate, 'attributeName') === FILL_OPACITY &&
    get(animate, 'calcMode') === 'discrete' &&
    get(animate, 'repeatCount') === 'indefinite'
  )
}

function parseAnimation(inner: string) {
  const animate = ANIMATE.exec(inner)
  if (!animate) return null

  const attrs = attrsOf(animate[1])
  const dur = get(attrs, 'dur')
  const values = get(attrs, 'values')?.split(';')
  if (!isDiscreteFlicker(attrs)) return null
  if (!dur || !values) return null

  return { dur, values }
}

function parseDot(rawAttrs: string, inner: string | undefined): Dot | null {
  const attrs = attrsOf(rawAttrs)
  const cx = Number(get(attrs, CX))
  if (!Number.isFinite(cx)) return null
  if (!inner || !ANIMATE.test(inner)) return { attrs, cx, values: null }

  const animation = parseAnimation(inner)

  return animation && { attrs, cx, values: animation.values, duration: animation.dur }
}

function parseTimeline(body: string): Timeline | null {
  const parsed = Array.from(body.matchAll(CIRCLE), ([, rawAttrs, inner]) =>
    parseDot(rawAttrs, inner),
  )
  const dots = parsed.filter((dot): dot is Dot => dot !== null)
  const animated = dots.filter((dot) => dot.values)
  const [first] = animated
  const frames = first?.values?.length ?? 0
  const isUniform = animated.every(
    (dot) => dot.values?.length === frames && dot.duration === first.duration,
  )
  const isEmpty = dots.length === 0 || frames === 0
  const hasInvalidDot = dots.length !== parsed.length

  if ([hasInvalidDot, isEmpty, !isUniform].some(Boolean)) return null

  return { dots, frames, duration: first.duration ?? '' }
}

function frameDot(dot: Dot, frame: number, width: number) {
  const moved = withAttr(dot.attrs, CX, num(dot.cx + frame * width))
  const attrs = dot.values ? withAttr(moved, FILL_OPACITY, dot.values[frame]) : moved

  return `<circle${serialize(attrs)}/>`
}

function frameBody(timeline: Timeline, width: number) {
  return Array.from({ length: timeline.frames }, (_, frame) =>
    timeline.dots.map((dot) => frameDot(dot, frame, width)).join(''),
  ).join('')
}

export function buildFlickerStrip(source: string): FlickerStrip | null {
  const root = ROOT.exec(source)
  if (!root) return null

  const rootAttrs = attrsOf(root[1])
  const viewBox = parseViewBox(rootAttrs)
  const timeline = parseTimeline(root[2])
  if (!viewBox || !timeline) return null

  const { minX, minY, width, height } = viewBox
  const { frames, duration } = timeline
  const stripViewBox = `${num(minX)} ${num(minY)} ${num(width * frames)} ${num(height)}`
  const stripAttrs = withAttr(
    withAttr(rootAttrs, 'viewBox', stripViewBox),
    'class',
    'size-full',
  ).filter(([name]) => !SIZE_ATTRS.includes(name))

  return {
    markup: `<svg${serialize(stripAttrs)}>${frameBody(timeline, width)}</svg>`,
    frames,
    duration,
  }
}
