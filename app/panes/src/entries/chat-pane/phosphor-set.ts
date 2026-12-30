import type { Icon, IconWeight } from '@phosphor-icons/react'

type GlyphModule = Record<string, Icon>

const SET = '../../../node_modules/@phosphor-icons/react/dist/csr/'
const GLYPHS = import.meta.glob<GlyphModule>(
  '../../../node_modules/@phosphor-icons/react/dist/csr/*.es.js',
)
const ICON_NAME = /^[a-z0-9]+(-[a-z0-9]+)*$/
const WEIGHT_SUFFIX = /-(fill|bold|duotone)$/

function componentOf(name: string): string {
  return name
    .split('-')
    .map((word) => word.charAt(0).toUpperCase() + word.slice(1))
    .join('')
}

async function inWeight(name: string, weight: IconWeight) {
  if (!ICON_NAME.test(name)) return null
  const component = componentOf(name)
  const load = GLYPHS[`${SET}${component}.es.js`]
  if (!load) return null
  return { Glyph: (await load())[`${component}Icon`], weight }
}

export function loadPhosphorIcon(name: string) {
  const suffix = WEIGHT_SUFFIX.exec(name)
  if (!suffix) return inWeight(name, 'regular')
  return inWeight(name.slice(0, suffix.index), suffix[1] as IconWeight)
}
