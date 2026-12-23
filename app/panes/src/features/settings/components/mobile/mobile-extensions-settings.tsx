import { useEffect, useState } from 'react'
import { CaretLeftIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { Switch } from '@/components/ui/toggle/switch'
import { LOCAL_HOST } from '@/features/hosts/types/local-host'
import { SettingRow } from '@/features/settings/components/form/setting-row'
import { SettingsCard } from '@/features/settings/components/form/settings-card'
import Section from '@/features/settings/components/form/settings-section'
import type { NativeExtensionsSettings } from '@/features/window/native-chrome/screen/settings/native-extensions-settings'
import type { PageIntent } from '@/features/window/native-chrome/chrome/page-intent'
import { postToShell, receiveShellSnapshots } from '@/lib/shell/shell-page-bridge'
import { cn } from '@/lib/styling/class-names'

type Extension = NativeExtensionsSettings['extensions'][number]
type Permission = Extension['permissions'][number]

const EXTENSIONS = 'Extensions'
const REVIEW = 'Review'
const QUIET = 'ghost'

const send = (intent: PageIntent) => postToShell('extensions', intent)
const turnOn = (id: string) => send({ type: 'setExtensionEnabled', id, enabled: true })

const TONES: Record<Extension['state']['tone'], string> = {
  plain: 'text-muted-foreground',
  success: 'text-success-foreground',
  warning: 'text-warning-foreground',
  error: 'text-destructive',
  pending: 'text-muted-foreground',
}

const NOTICES: Record<NativeExtensionsSettings['status'], string> = {
  loading: 'Loading extensions…',
  failed: 'Crowbar could not load the extensions — it could not reach the daemon.',
  ready: 'No extensions yet',
}

function Lines({ extension }: { extension: Extension }) {
  return (
    <>
      <p>{extension.identity}</p>
      <p className={cn(TONES[extension.state.tone])}>{extension.state.text}</p>
      {extension.updateWaiting && <p>Update waiting for review</p>}
      {extension.failure && (
        <p role="alert" className="text-destructive">
          {extension.failure}
        </p>
      )}
    </>
  )
}

interface Opening {
  onOpen: (id: string) => void
  onReview: (id: string) => void
}

function RowControl({ extension, onReview }: { extension: Extension } & Pick<Opening, 'onReview'>) {
  const { id, name, needsReview, enabled } = extension
  if (needsReview) {
    return (
      <Button size="sm" aria-label={`${REVIEW} ${name}`} onClick={() => onReview(id)}>
        {REVIEW}
      </Button>
    )
  }
  return (
    <Switch
      aria-label={`Turn ${name} on`}
      checked={enabled}
      onChange={(on) => send({ type: 'setExtensionEnabled', id, enabled: on })}
    />
  )
}

function ExtensionRow({ extension, onOpen, onReview }: { extension: Extension } & Opening) {
  const details = () => onOpen(extension.id)
  return (
    <SettingRow label={extension.name} description={<Lines extension={extension} />}>
      <div className="flex items-center gap-2">
        <RowControl extension={extension} onReview={onReview} />
        <Button
          variant={QUIET}
          size="sm"
          aria-label={`${extension.name} details`}
          data-setting-primary-control="true"
          onClick={details}
        >
          Details
        </Button>
      </div>
    </SettingRow>
  )
}

function PermissionRow({ id, permission }: { id: string; permission: Permission }) {
  const { capability, label, status, approved } = permission
  const verb = approved ? 'Revoke' : 'Approve'
  const type = approved ? 'revokeGrant' : 'approveGrant'
  const decide = () => send({ type, extension: id, capability })
  return (
    <div className="flex items-center justify-between gap-3 px-4 py-3">
      <div className="min-w-0 flex-1">
        <p className="ui-text-base">{label}</p>
        <p className="text-muted-foreground">{status}</p>
      </div>
      <Button variant="outline" size="sm" aria-label={`${verb} ${label}`} onClick={decide}>
        {verb}
      </Button>
    </div>
  )
}

function Permissions({ extension }: { extension: Extension }) {
  return (
    <>
      <h4 className="ui-font ui-text-sm px-4 pt-2 text-muted-foreground">Permissions</h4>
      {extension.permissions.length === 0 && (
        <p className="ui-font ui-text-sm px-4 py-2">Asks for no permissions.</p>
      )}
      <SettingsCard className="ui-font ui-text-sm">
        {extension.permissions.map((permission) => (
          <PermissionRow key={permission.capability} id={extension.id} permission={permission} />
        ))}
      </SettingsCard>
    </>
  )
}

function Listed({ heading, lines }: { heading: string; lines: string[] }) {
  if (lines.length === 0) return null
  return (
    <div>
      <h4 className="text-muted-foreground">{heading}</h4>
      <ul className="list-disc pl-5">
        {lines.map((line) => (
          <li key={line}>{line}</li>
        ))}
      </ul>
    </div>
  )
}

function Declared({ extension }: { extension: Extension }) {
  const asks = extension.asks.map((ask) => `${ask.label}: ${ask.sentence}`)
  const tools = extension.tools.map((tool) => `${tool.name}: ${tool.description}`)
  return (
    <>
      <Listed heading="Adds" lines={extension.adds} />
      <Listed heading="Asks for" lines={asks} />
      <Listed heading="Agent tools" lines={tools} />
    </>
  )
}

interface ReviewProps {
  extension: Extension
  host?: string
  onClose: () => void
}

function ReviewSheet({ extension, host, onClose }: ReviewProps) {
  const accept = () => {
    turnOn(extension.id)
    onClose()
  }
  return (
    <div role="group" aria-label={REVIEW} className="ui-font ui-text-sm space-y-3 px-4">
      <h3 className="ui-text-base font-medium">Turn on {extension.name}?</h3>
      <div>
        <p>{extension.identity}</p>
        {host && <p>On {host}</p>}
      </div>
      <Declared extension={extension} />
      <div className="flex justify-end gap-2">
        <Button variant={QUIET} onClick={onClose}>
          Not now
        </Button>
        <Button onClick={accept}>Turn on</Button>
      </div>
    </div>
  )
}

interface DetailProps {
  extension: Extension
  onBack: () => void
  onReview: () => void
}

function Detail({ extension, onBack, onReview }: DetailProps) {
  return (
    <Section title={extension.name} plain>
      <Button variant={QUIET} size="sm" onClick={onBack}>
        <CaretLeftIcon />
        {EXTENSIONS}
      </Button>
      <div className="ui-font ui-text-sm px-4 py-2">
        <p className="ui-text-base">{extension.name}</p>
        <Lines extension={extension} />
      </div>
      {extension.needsReview && <Button onClick={onReview}>{REVIEW}</Button>}
      <Permissions extension={extension} />
    </Section>
  )
}

function ExtensionList({
  snapshot,
  ...opening
}: { snapshot: NativeExtensionsSettings | null } & Opening) {
  const extensions = snapshot?.extensions ?? []
  return (
    <Section title={EXTENSIONS} plain>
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

export function MobileExtensionsSettings() {
  const [snapshot, setSnapshot] = useState<NativeExtensionsSettings | null>(null)
  const [shown, setShown] = useState<Shown | null>(null)
  useEffect(() => receiveShellSnapshots<NativeExtensionsSettings>('extensions', setSnapshot), [])
  const open = snapshot?.extensions.find((extension) => extension.id === shown?.id)
  const details = (id: string) => setShown({ id, reviewing: false })
  const review = (id: string) => setShown({ id, reviewing: true })
  const close = () => setShown(null)

  if (!open) return <ExtensionList snapshot={snapshot} onOpen={details} onReview={review} />
  if (shown?.reviewing) {
    const host = snapshot?.hostId === LOCAL_HOST.id ? undefined : snapshot?.hostName
    return <ReviewSheet extension={open} host={host} onClose={close} />
  }
  return <Detail extension={open} onBack={close} onReview={() => review(open.id)} />
}
