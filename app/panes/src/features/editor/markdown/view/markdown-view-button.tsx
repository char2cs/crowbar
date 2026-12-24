import { Code, TextAa } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { RICH_VIEW, type MarkdownView } from '@/features/editor/markdown/view/markdown-view'

export function MarkdownViewButton({ view, onClick }: { view: MarkdownView; onClick: () => void }) {
  const isRich = view === RICH_VIEW
  const label = isRich ? 'View markdown source' : 'View rich editor'
  return (
    <Button
      variant="ghost"
      size="sm"
      onClick={onClick}
      aria-label={label}
      tooltip={label}
      tooltipSide="bottom"
    >
      {isRich ? <Code /> : <TextAa />}
    </Button>
  )
}
