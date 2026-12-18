import { SEARCH_ENGINE_OPTIONS } from '@/features/browser/lib/address/search-engines'
import Section from '@/features/settings/components/row/settings-section'
import { ClearBrowsingDataSettingRow } from '@/features/settings/components/tabs/browser/clear-browsing-data-setting-row'
import { CustomSearchUrlSettingRow } from '@/features/settings/components/tabs/browser/custom-search-url-setting-row'
import { NumberSettingRow } from '@/features/settings/components/tabs/control/number-setting-row'
import { SelectSettingRow } from '@/features/settings/components/tabs/control/select-setting-row'
import { TextSettingRow } from '@/features/settings/components/tabs/control/text-setting-row'
import {
  BROWSER_ZOOM_MAX,
  BROWSER_ZOOM_MIN,
} from '@/features/settings/lib/storage/settings-normalization'
import { useSettingsStore } from '@/features/settings/store'

const ZOOM_STEP = 10

export const BrowserSettings = () => {
  const usesCustomEngine = useSettingsStore((s) => s.settings.browserSearchEngine === 'custom')

  return (
    <div className="space-y-4">
      <Section title="Navigation">
        <TextSettingRow
          setting="browserHomepage"
          label="Homepage"
          description="Page a new browser tab opens on; leave empty for a blank address bar"
          placeholder="https://example.com"
        />
        <SelectSettingRow
          setting="browserSearchEngine"
          label="Search Engine"
          description="Used when the address bar text is not a web address"
          options={SEARCH_ENGINE_OPTIONS}
        />
        {usesCustomEngine && <CustomSearchUrlSettingRow />}
      </Section>

      <Section title="Display">
        <NumberSettingRow
          setting="browserZoom"
          label="Page Zoom"
          description="Default zoom for pages, in percent; applies to tabs opened afterwards"
          min={String(BROWSER_ZOOM_MIN)}
          max={String(BROWSER_ZOOM_MAX)}
          step={ZOOM_STEP}
          width="number"
        />
      </Section>

      <Section title="Privacy">
        <ClearBrowsingDataSettingRow />
      </Section>
    </div>
  )
}
