import { useEffect, useEffectEvent, useState } from 'react'
import { CrowbarWordmark } from '@/components/ui/decoration/crowbar-wordmark'
import { CODE_SHAPE_NOTICE, usePairingFlow } from '@/features/hosts/hooks/use-pairing-flow'
import type { PairingFlow } from '@/features/hosts/types/pairing/pairing-flow'
import type { PairingPending } from '@/features/hosts/types/pairing/pairing-pending'
import type { ThemeMode } from '@/features/settings/types/theme-mode'
import {
  onNativeChromeIntent,
  setNativeChrome,
} from '@/features/window/native-chrome/native-chrome-bridge'
import type { NativeChromeIntent } from '@/features/window/native-chrome/chrome/native-chrome-intent'
import { useThemeVersion } from '@/features/editor/palette/use-theme-version'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { readNativePalette } from '@/lib/native/native-palette'

const WELCOME_LABEL = 'Let’s build together'
const TAGLINE = 'The IDE where agents do the heavy lifting.'

interface AddHostScreenProps {
  onPaired: (hostId: string) => void
  onCancel?: () => void
}

export function AddHostScreen({ onPaired, onCancel }: AddHostScreenProps) {
  const [connecting, setConnecting] = useState(onCancel !== undefined)
  const [attempt, setAttempt] = useState(0)

  useEffect(() => () => setNativeChrome({}), [])

  function handleDismiss() {
    if (onCancel) return onCancel()
    setConnecting(false)
    setAttempt((n) => n + 1)
  }

  function handlePaired(hostId: string) {
    setConnecting(false)
    onPaired(hostId)
  }

  return (
    <main className="relative h-dvh overflow-hidden bg-brand-ground">
      <Hero connecting={connecting} />
      <NativeConnect
        key={attempt}
        open={connecting}
        onStart={() => setConnecting(true)}
        onDismiss={handleDismiss}
        onPaired={handlePaired}
      />
    </main>
  )
}

interface NativeConnectProps {
  open: boolean
  onStart: () => void
  onDismiss: () => void
  onPaired: (hostId: string) => void
}

function Hero({ connecting }: { connecting: boolean }) {
  return (
    <div
      data-state={connecting ? 'open' : 'closed'}
      className="group absolute inset-x-0 top-1/2 flex -translate-y-[calc(50%+3rem)] flex-col items-center gap-4 px-6 text-center transition-[top,translate] duration-500 ease-out data-[state=open]:top-[calc(env(safe-area-inset-top)+2.5rem)] data-[state=open]:translate-y-0 motion-reduce:transition-none"
    >
      <CrowbarWordmark
        role="img"
        aria-label="Crowbar"
        className="w-44 -translate-y-3 scale-150 text-white transition-[translate,scale] duration-500 ease-out group-data-[state=open]:translate-y-0 group-data-[state=open]:scale-100 motion-reduce:transition-none"
      />
      <p className="max-w-xs translate-y-2 scale-115 text-base text-white/80 transition-[translate,scale] duration-500 ease-out group-data-[state=open]:translate-y-0 group-data-[state=open]:scale-100 motion-reduce:transition-none">
        {TAGLINE}
      </p>
    </div>
  )
}

interface ConnectChrome {
  open: boolean
  stage: PairingFlow['stage']
  name: string
  address: string
  code: string
  fingerprint: string
  busy: boolean
  error: string | null
  appearance: ThemeMode
}

function pushConnectChrome({ open, appearance, ...connect }: ConnectChrome) {
  setNativeChrome({
    accent: getComputedStyle(document.documentElement).getPropertyValue('--brand').trim(),
    welcome: { visible: !open, label: WELCOME_LABEL },
    connect: { open, ...connect },
    appearance,
    palette: readNativePalette(),
  })
}

function NativeConnect({ open, onStart, onDismiss, onPaired }: NativeConnectProps) {
  const [pending, setPending] = useState<PairingPending>(null)
  const flow = usePairingFlow({ onPaired, pending, onPendingChange: setPending })
  const { stage, name, address, code, fingerprint } = flow
  const error = flow.error ?? (flow.turnedAway ? CODE_SHAPE_NOTICE : null)
  const busy = pending !== null
  const themeVersion = useThemeVersion()
  const appearance = useSettingsStore((s) => s.settings.themeMode)

  useEffect(
    () =>
      pushConnectChrome({ open, stage, name, address, code, fingerprint, busy, error, appearance }),
    [open, stage, name, address, code, fingerprint, busy, error, themeVersion, appearance],
  )

  const handleIntent = useEffectEvent((intent: NativeChromeIntent) => {
    switch (intent.type) {
      case 'start':
        return onStart()
      case 'dismiss':
        return onDismiss()
      case 'back':
        return flow.back()
      case 'submitAddress':
        return void flow.submitAddress({ name: intent.name, address: intent.address })
      case 'confirmFingerprint':
        return flow.confirmFingerprint()
      case 'submitCode':
        return void flow.submitCode(intent.code)
    }
  })
  useEffect(() => onNativeChromeIntent(handleIntent), [])

  return null
}
