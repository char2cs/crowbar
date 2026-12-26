export interface ChromeButton {
  id: string
  icon: string
  side: 'leading' | 'trailing'
  label: string
  enabled: boolean
  intent?: string
}
