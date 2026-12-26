const MODE_NAMES: Record<string, string> = {
  '100644': 'regular file',
  '100755': 'executable file',
  '120000': 'symbolic link',
  '160000': 'submodule',
}

function modeWords(mode: string): string {
  const name = MODE_NAMES[mode]
  return name ? `${name} (${mode})` : mode
}

export function FileModeNote({ prevMode, mode }: { prevMode?: string; mode?: string }) {
  const known = Boolean(prevMode && mode)
  if (!known || prevMode === mode) return null
  const sentence = `Mode changed from ${modeWords(prevMode ?? '')} to ${modeWords(mode ?? '')}`
  return (
    <span className="rv-muted rv-clips" title={sentence}>
      {sentence}
    </span>
  )
}
