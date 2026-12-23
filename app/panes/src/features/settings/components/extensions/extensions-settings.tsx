import { useState } from 'react'
import { Button } from '@/components/ui/button/button'
import { Switch } from '@/components/ui/toggle/switch'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { ExtensionDetail } from '@/features/settings/components/extensions/extension-detail'
import {
  ExtensionLines,
  type Extension,
} from '@/features/settings/components/extensions/extension-lines'
import { ExtensionReview } from '@/features/settings/components/extensions/extension-review'
import { SettingRow } from '@/features/settings/components/form/setting-row'
import { SettingsCard } from '@/features/settings/components/form/settings-card'
import Section from '@/features/settings/components/form/settings-section'
import type {
  ExtensionIntent,
  NativeExtensionsSettings,
} from '@/features/window/native-chrome/screen/settings/native-extensions-settings'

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

interface Shown {
  id: string
  reviewing: boolean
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
  const open = held && (shown?.reviewing || held.enabled) ? held : undefined
  const details = (id: string) => setShown({ id, reviewing: false })
  const review = (id: string) => setShown({ id, reviewing: true })
  const close = () => setShown(null)

  if (!open) {
    return <ExtensionList snapshot={snapshot} send={send} onOpen={details} onReview={review} />
  }
  if (shown?.reviewing) {
    const host = snapshot?.hostId === LOCAL_HOST.id ? undefined : snapshot?.hostName
    return <ExtensionReview extension={open} host={host} send={send} onClose={close} />
  }
  return (
    <ExtensionDetail extension={open} send={send} onBack={close} onReview={() => review(open.id)} />
  )
}
