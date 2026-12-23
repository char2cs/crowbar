import { useState } from 'react'
import { Button } from '@/components/ui/button/button'
import { Switch } from '@/components/ui/toggle/switch'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { ExtensionDetail } from '@/features/settings/components/extensions/extension-detail'
import { ExtensionLines } from '@/features/settings/components/extensions/extension-lines'
import { ExtensionReview } from '@/features/settings/components/extensions/extension-review'
import { SettingRow } from '@/features/settings/components/form/setting-row'
import { SettingsCard } from '@/features/settings/components/form/settings-card'
import Section from '@/features/settings/components/form/settings-section'
import type { NativeExtensionsSettings } from '@/features/window/native-chrome/screen/settings/native-extensions-settings'
import type { ExtensionIntent } from '@/features/window/native-chrome/screen/settings/extension-intent'

type Extension = NativeExtensionsSettings['extensions'][number]

type Send = (intent: ExtensionIntent) => void

const NOTICES: Record<NativeExtensionsSettings['status'], string> = {
  loading: 'Loading extensions…',
  failed: 'Crowbar could not load the extensions — it could not reach the daemon.',
  ready: 'No extensions yet',
}

interface Opening {
  send: Send
  onOpen: (id: string) => void
  onReview: (id: string) => void
}

function RowControls({ extension, send, onReview }: { extension: Extension } & Opening) {
  const { id, name, needsReview, enabled, update } = extension
  return (
    <>
      {(needsReview || update) && (
        <Button size="sm" aria-label={`Review ${name}`} onClick={() => onReview(id)}>
          Review
        </Button>
      )}
      {!needsReview && (
        <Switch
          aria-label={`Turn ${name} on`}
          checked={enabled}
          onChange={(on) => send({ type: 'setExtensionEnabled', id, enabled: on })}
        />
      )}
    </>
  )
}

function ExtensionRow({ extension, ...opening }: { extension: Extension } & Opening) {
  const { id, name, enabled } = extension
  return (
    <SettingRow
      label={name}
      description={<ExtensionLines extension={extension} />}
      activatesOnTap={enabled}
    >
      <div className="flex items-center gap-2">
        <RowControls extension={extension} {...opening} />
        {enabled && (
          <Button
            variant="ghost"
            size="sm"
            aria-label={`${name} details`}
            data-setting-primary-control="true"
            onClick={() => opening.onOpen(id)}
          >
            Details
          </Button>
        )}
      </div>
    </SettingRow>
  )
}

function ExtensionList({
  snapshot,
  ...opening
}: { snapshot: NativeExtensionsSettings | null } & Opening) {
  const extensions = snapshot?.extensions ?? []
  return (
    <Section title="Extensions" plain>
      {extensions.length === 0 && (
        <p className="ui-font ui-text-sm px-4 py-2 text-muted-foreground">
          {NOTICES[snapshot?.status ?? 'loading']}
        </p>
      )}
      <SettingsCard>
        {extensions.map((extension) => (
          <ExtensionRow key={extension.id} extension={extension} {...opening} />
        ))}
      </SettingsCard>
    </Section>
  )
}

const PAGE = 'page'
const TURN_ON = 'turnOn'
const UPDATE = 'update'

interface Shown {
  id: string
  view: typeof PAGE | typeof TURN_ON | typeof UPDATE
}

function stillShown(shown: Shown, extension: Extension): boolean {
  if (shown.view === UPDATE) return Boolean(extension.update)
  return shown.view === TURN_ON || extension.enabled
}

export function ExtensionsSettings({
  snapshot,
  send,
}: {
  snapshot: NativeExtensionsSettings | null
  send: Send
}) {
  const [shown, setShown] = useState<Shown | null>(null)
  const held = snapshot?.extensions.find((extension) => extension.id === shown?.id)
  const gone = Boolean(held && shown && !stillShown(shown, held))
  if (gone) setShown(null)
  const open = gone ? undefined : held
  const details = (id: string) => setShown({ id, view: PAGE })
  const review = (id: string) => {
    const asked = snapshot?.extensions.find((extension) => extension.id === id)
    const updating = !asked?.needsReview && asked?.update
    setShown({ id, view: updating ? UPDATE : TURN_ON })
  }
  const close = () => setShown(null)

  if (!open) {
    return <ExtensionList snapshot={snapshot} send={send} onOpen={details} onReview={review} />
  }
  if (shown?.view === PAGE) {
    return (
      <ExtensionDetail
        extension={open}
        send={send}
        onBack={close}
        onReview={() => review(open.id)}
      />
    )
  }
  const host = snapshot?.hostId === LOCAL_HOST.id ? undefined : snapshot?.hostName
  return (
    <ExtensionReview
      extension={open}
      updating={shown?.view === UPDATE}
      host={host}
      send={send}
      onClose={close}
    />
  )
}
