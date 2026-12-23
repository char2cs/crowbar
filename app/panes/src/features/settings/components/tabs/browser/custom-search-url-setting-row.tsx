import { isUsableSearchTemplate } from '@/features/browser/lib/address/search-engines'
import { TextSettingRow } from '@/features/settings/components/tabs/text-setting-row'
import { useSettingsStore } from '@/features/settings/stores/settings-store'

const INVALID_DESCRIPTION =
  'Must be an http(s) address containing %s; DuckDuckGo is used until it is'
const VALID_DESCRIPTION = 'Search address for the custom engine, with %s where the query goes'

export function CustomSearchUrlSettingRow() {
  const customUrl = useSettingsStore((state) => state.settings.browserCustomSearchUrl)
  const customInvalid = customUrl.trim() !== '' && !isUsableSearchTemplate(customUrl.trim())
  return (
    <TextSettingRow
      setting="browserCustomSearchUrl"
      label="Custom Search URL"
      description={customInvalid ? INVALID_DESCRIPTION : VALID_DESCRIPTION}
      placeholder="https://kagi.com/search?q=%s"
      invalid={customInvalid}
    />
  )
}
