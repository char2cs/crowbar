import { CaretLeftIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { Input } from '@/components/ui/input/input'
import { Switch } from '@/components/ui/toggle/switch'
import { ExtensionLines } from '@/features/settings/components/extensions/extension-lines'
import { SettingRow } from '@/features/settings/components/form/setting-row'
import { SettingsCard } from '@/features/settings/components/form/settings-card'
import Section from '@/features/settings/components/form/settings-section'
import type { ExtensionIntent } from '@/features/window/native-chrome/screen/settings/extension-intent'
import type { NativeExtensionsSettings } from '@/features/window/native-chrome/screen/settings/native-extensions-settings'
import { LITERAL_TEXT } from '@/lib/interaction/literal-text'

type Extension = NativeExtensionsSettings['extensions'][number]

type Send = (intent: ExtensionIntent) => void
type Setting = Extension['settings'][number]
type SettingValue = Setting['value']

const NUMBER = 'number'
const NOTE = 'ui-font ui-text-sm px-4 py-2'

function PermissionRow({
  id,
  permission,
  send,
}: {
  id: string
  permission: Extension['permissions'][number]
  send: Send
}) {
  const { capability, label, status, approved } = permission
  const verb = approved ? 'Revoke' : 'Approve'
  const type = approved ? 'revokeGrant' : 'approveGrant'
  return (
    <div className="flex items-center justify-between gap-3 px-4 py-3">
      <div className="min-w-0 flex-1">
        <p className="ui-text-base">{label}</p>
        <p className="text-muted-foreground">{status}</p>
      </div>
      <Button
        variant="outline"
        size="sm"
        aria-label={`${verb} ${label}`}
        onClick={() => send({ type, extension: id, capability })}
      >
        {verb}
      </Button>
    </div>
  )
}

function Permissions({ extension, send }: { extension: Extension; send: Send }) {
  return (
    <>
      <h4 className="ui-font ui-text-sm px-4 pt-2 text-muted-foreground">Permissions</h4>
      {extension.permissions.length === 0 && <p className={NOTE}>Asks for no permissions.</p>}
      <SettingsCard className="ui-font ui-text-sm">
        {extension.permissions.map((permission) => (
          <PermissionRow
            key={permission.capability}
            id={extension.id}
            permission={permission}
            send={send}
          />
        ))}
      </SettingsCard>
    </>
  )
}

function SettingControl({
  setting,
  write,
}: {
  setting: Setting
  write: (value: SettingValue) => void
}) {
  const { type, value, title } = setting
  if (type === 'boolean') {
    return <Switch aria-label={title} checked={value === true} onChange={write} size="sm" />
  }
  const commit = (text: string) => {
    const next = type === NUMBER ? Number(text) : text
    const usable = type !== NUMBER || (text.trim() !== '' && Number.isFinite(next))
    if (usable && next !== value) write(next)
  }
  return (
    <Input
      {...LITERAL_TEXT}
      key={String(value)}
      size="sm"
      type={type === NUMBER ? NUMBER : 'text'}
      aria-label={title}
      defaultValue={String(value)}
      onBlur={(e) => commit(e.currentTarget.value)}
      onKeyDown={(e) => e.key === 'Enter' && commit(e.currentTarget.value)}
    />
  )
}

function ExtensionSetting({ id, setting, send }: { id: string; setting: Setting; send: Send }) {
  const { key, space, title, description, changed } = setting
  const write = (value?: SettingValue) =>
    send({ type: 'setExtensionSetting', extension: id, key, space, value })
  return (
    <SettingRow label={title} description={description} onReset={() => write()} canReset={changed}>
      <SettingControl setting={setting} write={write} />
    </SettingRow>
  )
}

function OwnSettings({ extension, send }: { extension: Extension; send: Send }) {
  const sections = [...new Set(extension.settings.map((setting) => setting.section))]
  if (sections.length === 0) {
    return <p className={NOTE}>No settings of its own</p>
  }
  return sections.map((section) => (
    <Section key={section} title={section}>
      {extension.settings.map((setting) =>
        setting.section === section ? (
          <ExtensionSetting key={setting.key} id={extension.id} setting={setting} send={send} />
        ) : null,
      )}
    </Section>
  ))
}

interface DetailProps {
  extension: Extension
  send: Send
  onBack: () => void
  onReview: () => void
}

export function ExtensionDetail({ extension, send, onBack, onReview }: DetailProps) {
  const reviewable = extension.needsReview || Boolean(extension.update)
  return (
    <Section title={extension.name} plain>
      <Button variant="ghost" size="sm" onClick={onBack}>
        <CaretLeftIcon />
        Extensions
      </Button>
      <div className={NOTE}>
        <p className="ui-text-base">{extension.name}</p>
        <ExtensionLines extension={extension} />
      </div>
      {reviewable && <Button onClick={onReview}>Review</Button>}
      <OwnSettings extension={extension} send={send} />
      <Permissions extension={extension} send={send} />
    </Section>
  )
}
