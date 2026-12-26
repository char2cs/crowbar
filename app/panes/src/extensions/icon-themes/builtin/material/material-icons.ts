import { iconThemeRegistry } from '../../icon-theme-registry'

type MaterialIcons = typeof import('material-file-icons')

const loaded: { icons: MaterialIcons | null; loading: Promise<void> | null } = {
  icons: null,
  loading: null,
}

function loadMaterialIcons(): Promise<void> {
  loaded.loading ??= import('material-file-icons').then((mod) => {
    loaded.icons = mod
    iconThemeRegistry.notifyChanged()
  })
  return loaded.loading
}

export function materialIconSvg(fileName: string): string | null {
  if (loaded.icons) return loaded.icons.getIcon(fileName).svg
  void loadMaterialIcons()
  return null
}
