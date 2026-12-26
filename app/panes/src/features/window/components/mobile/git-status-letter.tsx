import { cn } from '@/lib/styling/class-names'

const LABELS: Readonly<Record<string, string>> = Object.freeze({
  M: 'Modified',
  A: 'Added',
  D: 'Deleted',
  U: 'Untracked',
  R: 'Renamed',
})

const TONE_COLOURS: Readonly<Record<string, string>> = Object.freeze({
  positive: 'text-git-added',
  negative: 'text-git-deleted',
  warning: 'text-git-modified',
  accent: 'text-git-renamed',
})

interface GitMark {
  letter: string
  tone: string
}

export function gitColourOf({ letter, tone }: GitMark): string {
  if (letter === 'U') return 'text-git-untracked'
  return Object.hasOwn(TONE_COLOURS, tone) ? TONE_COLOURS[tone] : ''
}

export function GitStatusLetter({ letter, tone }: GitMark) {
  return (
    <span
      className={cn(
        'file-tree-git-letter shrink-0 select-none font-mono text-[length:calc(10px*var(--app-ui-scale))] leading-none opacity-80',
        gitColourOf({ letter, tone }),
      )}
      aria-label={Object.hasOwn(LABELS, letter) ? LABELS[letter] : letter}
    >
      {letter}
    </span>
  )
}
