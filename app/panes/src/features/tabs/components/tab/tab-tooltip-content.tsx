import { isEditorContent, type PaneContent } from '@/features/panes/types/content/pane-content'

interface TabTooltipContentProps {
  buffer: PaneContent
  displayName: string
  readOnly: boolean
}

export function TabTooltipContent({ buffer, displayName, readOnly }: TabTooltipContentProps) {
  return (
    <>
      <div>{displayName}</div>
      {isEditorContent(buffer) && <div className="text-muted-foreground">{buffer.path}</div>}
      {readOnly && <div className="text-muted-foreground">Read-only: this branch is locked</div>}
    </>
  )
}
