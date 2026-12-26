import type { NativeExtensionsSettings } from '@/features/window/native-chrome/screen/settings/native-extensions-settings'
import { Button } from '@/components/ui/button/button'
import type { ExtensionIntent } from '@/features/window/native-chrome/screen/settings/extension-intent'

type Extension = NativeExtensionsSettings['extensions'][number]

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

interface Asked {
  title: string
  identity: string
  confirm: string
  intent: ExtensionIntent
  adds: string[]
  asks: Extension['asks']
  commands: string[]
  tools: Extension['tools']
}

function turnOnOf(extension: Extension): Asked {
  const { id, name, identity } = extension
  const intent: ExtensionIntent = { type: 'setExtensionEnabled', id, enabled: true }
  const title = `Turn on ${name}?`
  return { ...extension, title, identity, confirm: 'Turn on', intent, commands: [] }
}

function updateOf(extension: Extension, update: NonNullable<Extension['update']>): Asked {
  const { id, name, identity } = extension
  const author = identity.slice(identity.indexOf(' · ') + 1)
  return {
    ...update,
    title: `Update ${name} to ${update.version}?`,
    identity: `${update.version} ${author}`,
    confirm: 'Update',
    intent: { type: 'acceptUpdate', id },
  }
}

interface ReviewProps {
  extension: Extension
  updating: boolean
  host?: string
  send: (intent: ExtensionIntent) => void
  onClose: () => void
}

export function ExtensionReview({ extension, updating, host, send, onClose }: ReviewProps) {
  const { update } = extension
  const asked = updating && update ? updateOf(extension, update) : turnOnOf(extension)
  const accept = () => {
    send(asked.intent)
    onClose()
  }
  return (
    <div role="group" aria-label="Review" className="ui-font ui-text-sm space-y-3 px-4">
      <h3 className="ui-text-base font-medium">{asked.title}</h3>
      <div>
        <p>{asked.identity}</p>
        {host && <p>On {host}</p>}
      </div>
      <Listed heading="Adds" lines={asked.adds} />
      <Listed heading="Asks for" lines={asked.asks.map((ask) => `${ask.label}: ${ask.sentence}`)} />
      <Listed heading="Commands" lines={asked.commands} />
      <Listed
        heading="Agent tools"
        lines={asked.tools.map((tool) => `${tool.name}: ${tool.description}`)}
      />
      <div className="flex justify-end gap-2">
        <Button variant="ghost" onClick={onClose}>
          Not now
        </Button>
        <Button onClick={accept}>{asked.confirm}</Button>
      </div>
    </div>
  )
}
