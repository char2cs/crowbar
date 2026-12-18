import { normalizeBrowserUrl } from '@/features/browser/lib/address/normalize-url'
import { searchTemplateFor } from '@/features/browser/lib/address/search-engines'
import type { Settings } from '@/features/settings/types/state/settings'

export function browserHomepage(
  settings: Pick<Settings, 'browserHomepage' | 'browserSearchEngine' | 'browserCustomSearchUrl'>,
): string | undefined {
  const template = searchTemplateFor(settings.browserSearchEngine, settings.browserCustomSearchUrl)
  return normalizeBrowserUrl(settings.browserHomepage, template) ?? undefined
}
