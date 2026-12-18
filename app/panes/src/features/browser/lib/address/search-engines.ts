import type { SearchEngine } from './search-engine'

const CUSTOM = 'custom'

export const SEARCH_ENGINE_OPTIONS: ReadonlyArray<{ value: SearchEngine; label: string }> = [
  { value: 'duckduckgo', label: 'DuckDuckGo' },
  { value: 'google', label: 'Google' },
  { value: 'bing', label: 'Bing' },
  { value: 'brave', label: 'Brave Search' },
  { value: CUSTOM, label: 'Custom' },
]

const TEMPLATES: Record<Exclude<SearchEngine, typeof CUSTOM>, string> = {
  duckduckgo: 'https://duckduckgo.com/?q=%s',
  google: 'https://www.google.com/search?q=%s',
  bing: 'https://www.bing.com/search?q=%s',
  brave: 'https://search.brave.com/search?q=%s',
}

export function isUsableSearchTemplate(template: string): boolean {
  return /^https?:\/\/\S+$/i.test(template) && template.includes('%s')
}

export function searchTemplateFor(engine: SearchEngine, customTemplate: string): string {
  if (engine === CUSTOM && isUsableSearchTemplate(customTemplate.trim())) {
    return customTemplate.trim()
  }
  return engine === CUSTOM ? TEMPLATES.duckduckgo : TEMPLATES[engine]
}
