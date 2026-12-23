import type { NativeExtensionsSettings } from '@/features/window/native-chrome/screen/settings/native-extensions-settings'
import { cn } from '@/lib/styling/class-names'

export type Extension = NativeExtensionsSettings['extensions'][number]

const TONES: Record<Extension['state']['tone'], string> = {
  plain: 'text-muted-foreground',
  success: 'text-success-foreground',
  warning: 'text-warning-foreground',
  error: 'text-destructive',
  pending: 'text-muted-foreground',
}

export function ExtensionLines({ extension }: { extension: Extension }) {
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
