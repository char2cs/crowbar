import { useRootProperty } from './use-root-property'

type ThemeType = 'dark' | 'light'

const DARK: ThemeType = 'dark'
const LIGHT: ThemeType = 'light'

export function useThemeType(): ThemeType {
  return useRootProperty('--theme-type') === DARK ? DARK : LIGHT
}
