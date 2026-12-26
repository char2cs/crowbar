import { useEffect, useRef, useState, type ComponentProps, type FormEvent } from 'react'
import {
  ArrowClockwiseIcon,
  ArrowLeftIcon,
  ArrowRightIcon,
  CrosshairIcon,
} from '@phosphor-icons/react'
import { useStore } from 'zustand'
import { Button } from '@/components/ui/button/button'
import { Badge } from '@/components/ui/badge/badge'
import { Input } from '@/components/ui/input/input'
import { report } from '@/lib/errors/report'
import { useBufferActions, useBufferById } from '@/features/workspace/stores/hooks/use-buffer-store'
import { useBrowserOccluded } from '@/features/browser/use-browser-occluded'
import { usePointerPick } from '@/features/browser/use-pointer-pick'
import { useBrowserWebview } from '@/features/browser/use-browser-webview'
import { browserApi } from '@/lib/browser/browser-bridge'
import { useBrowserAgentStore } from '@/features/browser/lib/agent-activity-store'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import { useEffectiveChordMap } from '@/features/keymaps/use-effective-keymap'
import { eventMatchesChord } from '@/features/keymaps/lib/chord'
import { BROWSER_TOGGLE_PICK } from '@/features/keymaps/lib/registry'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { searchTemplateFor } from '@/features/browser/lib/address/search-engines'
import { normalizeBrowserUrl } from '@/features/browser/lib/address/normalize-url'
import { LITERAL_TEXT } from '@/lib/interaction/literal-text'

interface BrowserPaneProps {
  paneId: string
  bufferId: string
  visible: boolean
}

type ToolbarButtonProps = Omit<ComponentProps<typeof Button>, 'type' | 'variant' | 'size'>

function ToolbarButton(props: ToolbarButtonProps) {
  return <Button type="button" variant="ghost" size="icon-sm" {...props} />
}

const NAV_BUTTONS = [
  { label: 'Back', method: 'back', action: 'Go back', Icon: ArrowLeftIcon },
  { label: 'Forward', method: 'forward', action: 'Go forward', Icon: ArrowRightIcon },
  { label: 'Reload', method: 'reload', action: 'Reload the page', Icon: ArrowClockwiseIcon },
] as const

function NavButtons({ bufferId, hasUrl }: { bufferId: string; hasUrl: boolean }) {
  return NAV_BUTTONS.map(({ label, method, action, Icon }) => (
    <ToolbarButton
      key={label}
      aria-label={label}
      disabled={!hasUrl}
      onClick={() =>
        void browserApi[method](bufferId).catch((err: unknown) => report(err, { action }))
      }
    >
      <Icon />
    </ToolbarButton>
  ))
}

function pickKeyHandler(chord: string, onToggle: () => void) {
  return (e: KeyboardEvent) => {
    if (e.repeat || !eventMatchesChord(e, chord)) return
    e.preventDefault()
    onToggle()
  }
}

interface PickShortcutOptions {
  paneId: string
  armed: boolean
  onToggle: () => void
}

function usePickShortcut({ paneId, armed, onToggle }: PickShortcutOptions) {
  const focused = useStore(windowPaneStore, (s) => s.activePaneId === paneId)
  const chord = useEffectiveChordMap()[BROWSER_TOGGLE_PICK]
  const active = armed && focused && Boolean(chord)
  useEffect(() => {
    if (!active || !chord) return
    const onKey = pickKeyHandler(chord, onToggle)
    window.addEventListener('keydown', onKey, true)
    return () => window.removeEventListener('keydown', onKey, true)
  }, [active, chord, onToggle])
}

interface AddressBarOptions {
  bufferId: string
  url: string
  visible: boolean
}

function useAddressBar({ bufferId, url, visible }: AddressBarOptions) {
  const { setBrowserLocation } = useBufferActions()
  const inputRef = useRef<HTMLInputElement>(null)
  const [draft, setDraft] = useState<string | null>(null)
  const searchEngine = useSettingsStore((s) => s.settings.browserSearchEngine)
  const customSearchUrl = useSettingsStore((s) => s.settings.browserCustomSearchUrl)
  const hasUrl = url !== ''

  useEffect(() => {
    if (!hasUrl && visible) inputRef.current?.focus()
  }, [hasUrl, visible])

  const onSubmit = (event: FormEvent) => {
    event.preventDefault()
    const next = normalizeBrowserUrl(draft ?? url, searchTemplateFor(searchEngine, customSearchUrl))
    if (!next) return
    if (hasUrl)
      void browserApi
        .navigate(bufferId, next)
        .catch((err: unknown) => report(err, { action: 'Go to the page' }))
    setBrowserLocation(bufferId, { url: next })
    setDraft(null)
  }

  return {
    inputRef,
    value: draft ?? url,
    onChange: setDraft,
    onBlur: () => setDraft(null),
    onSubmit,
  }
}

type AddressBar = ReturnType<typeof useAddressBar>

interface ToolbarProps {
  bufferId: string
  hasUrl: boolean
  picking: boolean
  onTogglePick: () => void
  address: AddressBar
}

function BrowserToolbar({ bufferId, hasUrl, picking, onTogglePick, address }: ToolbarProps) {
  const agentActive = useBrowserAgentStore((s) => (s.active[bufferId] ?? 0) > 0)
  return (
    <form
      onSubmit={address.onSubmit}
      className="flex shrink-0 items-center gap-1 border-b border-border px-2 py-1.5"
    >
      <NavButtons bufferId={bufferId} hasUrl={hasUrl} />
      <ToolbarButton
        aria-label="Pick element"
        aria-pressed={picking}
        tooltip="Pick element (copy pointer)"
        active={picking}
        disabled={!hasUrl}
        onClick={onTogglePick}
      >
        <CrosshairIcon />
      </ToolbarButton>
      {agentActive && <Badge variant="info">Agent</Badge>}
      <Input
        {...LITERAL_TEXT}
        ref={address.inputRef}
        aria-label="Address"
        size="sm"
        placeholder="Search or enter address"
        value={address.value}
        onChange={(e) => address.onChange(e.target.value)}
        onBlur={address.onBlur}
      />
    </form>
  )
}

export function BrowserPane({ paneId, bufferId, visible }: BrowserPaneProps) {
  const buffer = useBufferById(bufferId)
  const occluded = useBrowserOccluded(paneId)
  const placeholderRef = useRef<HTMLDivElement>(null)
  const url = buffer?.type === 'browser' ? buffer.url : ''
  const hasUrl = url !== ''
  const onScreen = visible && !occluded
  const address = useAddressBar({ bufferId, url, visible })

  useBrowserWebview({ bufferId, hasUrl, visible: onScreen, placeholderRef })
  const { picking, toggle } = usePointerPick({ bufferId, visible: onScreen })
  usePickShortcut({ paneId, armed: hasUrl && visible, onToggle: toggle })

  return (
    <div className="flex h-full flex-col bg-background">
      <BrowserToolbar
        bufferId={bufferId}
        hasUrl={hasUrl}
        picking={picking}
        onTogglePick={toggle}
        address={address}
      />
      <div ref={placeholderRef} className="min-h-0 flex-1" />
    </div>
  )
}
