import { useEffect, useState } from 'react'
import type { Dispatch, SetStateAction } from 'react'
import { Button } from '@/components/ui/button/button'
import { primitiveConfirm } from '@/components/ui/primitive-dialog/primitive-dialog'
import { SettingRow } from '@/features/settings/components/form/setting-row'
import { toast } from '@/features/window/stores/notice/toast-store'
import { browserApi } from '@/lib/browser/browser-bridge'
import { report } from '@/lib/errors/report'

const CLEAR_UNAVAILABLE =
  'Not available on this system: browser tabs share their storage with the app itself, so clearing it would erase app data too.'
const CLEAR_AVAILABLE = 'Delete cookies, cache and site storage of every browser tab'

function reportClearFailure(error: unknown) {
  report(error, {
    action: 'Could not clear browsing data',
    fallback: typeof error === 'string' ? error : undefined,
  })
}

async function clearBrowsingData() {
  const confirmed = await primitiveConfirm(
    'This signs you out of every site and deletes cached files and site storage of all browser tabs. Open pages keep what they already loaded until they reload.',
    { title: 'Clear browsing data?', confirmLabel: 'Clear data' },
  )
  if (!confirmed) return
  try {
    await browserApi.clearData()
    toast.success('Browsing data cleared', 'Reload open pages to see the change.')
  } catch (error) {
    reportClearFailure(error)
  }
}

function watchClearDataCapability(onResult: Dispatch<SetStateAction<boolean>>): () => void {
  let live = true
  browserApi
    .capabilities()
    .then((caps) => live && onResult(caps.clearData))
    .catch(() => live && onResult(false))
  return () => {
    live = false
  }
}

export function ClearBrowsingDataSettingRow() {
  const [canClearData, setCanClearData] = useState(false)

  useEffect(() => watchClearDataCapability(setCanClearData), [])

  return (
    <SettingRow
      label="Clear Browsing Data"
      description={canClearData ? CLEAR_AVAILABLE : CLEAR_UNAVAILABLE}
    >
      <Button
        variant="outline"
        size="sm"
        aria-label="Clear browsing data"
        disabled={!canClearData}
        onClick={() => void clearBrowsingData()}
      >
        Clear data
      </Button>
    </SettingRow>
  )
}
