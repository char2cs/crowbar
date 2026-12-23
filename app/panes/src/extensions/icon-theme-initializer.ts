import { iconThemeRegistry } from './icon-themes/icon-theme-registry'
import type { IconThemeSource } from '@/extensions/icon-themes/icon-theme-source'
import { classicIconTheme } from './icon-themes/builtin/classic-theme'
import { materialIconTheme } from './icon-themes/builtin/material/material-theme'
import { colorfulMaterialIconTheme } from './icon-themes/builtin/material/colorful-material-theme'
import { compactIconTheme } from './icon-themes/builtin/compact-theme'
import { minimalIconTheme } from './icon-themes/builtin/minimal-theme'
import { noneIconTheme } from './icon-themes/builtin/none-theme'

const BUILTIN_SOURCE: IconThemeSource = { extensionId: 'builtin', isBundled: true }

export function initializeIconThemes() {
  iconThemeRegistry.registerTheme(classicIconTheme, BUILTIN_SOURCE)
  iconThemeRegistry.registerTheme(materialIconTheme, BUILTIN_SOURCE)
  iconThemeRegistry.registerTheme(colorfulMaterialIconTheme, BUILTIN_SOURCE)
  iconThemeRegistry.registerTheme(compactIconTheme, BUILTIN_SOURCE)
  iconThemeRegistry.registerTheme(minimalIconTheme, BUILTIN_SOURCE)
  iconThemeRegistry.registerTheme(noneIconTheme, BUILTIN_SOURCE)
}
