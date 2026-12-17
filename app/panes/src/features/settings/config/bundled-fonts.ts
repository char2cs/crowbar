import type { FontInfo } from '@/features/settings/stores/types/font-info'

const REGULAR_STYLE = 'Regular'

export const BUNDLED_FONTS: FontInfo[] = [
  {
    name: 'CalSansUI',
    family: 'CalSansUI',
    style: REGULAR_STYLE,
    is_monospace: false,
  },
  {
    name: 'Geist Variable',
    family: 'Geist Variable',
    style: REGULAR_STYLE,
    is_monospace: false,
  },
  {
    name: 'Instrument Serif',
    family: 'Instrument Serif',
    style: REGULAR_STYLE,
    is_monospace: false,
  },
  {
    name: 'Geist Mono Variable',
    family: 'Geist Mono Variable',
    style: REGULAR_STYLE,
    is_monospace: true,
  },
]
