import { useEffect, useMemo, useState } from 'react'

interface ThemeSummary {
  id: string
  name: string
}

interface ThemeOptionSource {
  getAllThemes(): ThemeSummary[]
  getTheme(id: string): ThemeSummary | undefined
  onRegistryChange(callback: () => void): () => void
}

interface ThemeOption {
  value: string
  label: string
}

function toOption(theme: ThemeSummary): ThemeOption {
  return { value: theme.id, label: theme.name }
}

export function useThemeOptions(registry: ThemeOptionSource, selectedId: string): ThemeOption[] {
  const [options, setOptions] = useState<ThemeOption[]>([])

  useEffect(() => {
    const load = () => setOptions(registry.getAllThemes().map(toOption))
    load()
    return registry.onRegistryChange(load)
  }, [registry])

  return useMemo(() => {
    if (options.some((o) => o.value === selectedId)) return options
    const fallback = registry.getTheme(selectedId)
    if (!fallback) return options
    return [toOption(fallback), ...options]
  }, [options, registry, selectedId])
}
