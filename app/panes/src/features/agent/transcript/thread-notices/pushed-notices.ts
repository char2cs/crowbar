import type { SpaceDecorations } from '@/core/entities/extension/space-decorations'
import type { SlotNotice } from '@/sdk/slot/footer/slot-notice'

type Decorations = NonNullable<SpaceDecorations['thread']>[string]

const SURFACE = 'thread.notices'

type Pushed = Omit<SlotNotice, 'extensionId'>

function isNotice(data: unknown): data is Pushed {
  const isRecord = typeof data === 'object' && data !== null
  return isRecord && typeof (data as Pushed).text === 'string'
}

export function pushedNotices(decorations: Decorations | undefined): SlotNotice[] {
  return (decorations ?? []).flatMap(({ owner, surface, kind, data }) => {
    const elsewhere = surface !== SURFACE || kind !== 'notice'
    if (elsewhere || !isNotice(data)) return []
    return [{ ...data, extensionId: owner }]
  })
}

export function actionKey(extensionId: string, action = '', params = {}): string {
  return JSON.stringify([extensionId, action, params])
}
