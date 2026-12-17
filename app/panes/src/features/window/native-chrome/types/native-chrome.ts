import type { ConnectSheet } from '@/features/window/native-chrome/types/connect-sheet'
import type { ChromeHeaders } from '@/features/window/native-chrome/types/chrome-headers'
import type { ChromeReveal } from '@/features/window/native-chrome/types/chrome-reveal'
import type { NativePalette } from '@/features/window/native-chrome/types/native-palette'
import type { HostDotState } from '@/features/hosts/types/host-dot-state'
export interface NativeChrome {
  accent: string
  welcome: { visible: boolean; label: string }
  brandGround: string
  connect: ConnectSheet
  headers: ChromeHeaders
  reveal: ChromeReveal
  ack: number
  hostPlace: 'local' | 'remote'
  hostStatus: HostDotState
  appearance: 'light' | 'dark' | 'system'
  settings: {
    open: boolean
    theme: string
    themes: { id: string; name: string }[]
    pages: { id: string; label: string; icon: string }[]
  }
  palette: NativePalette
}
