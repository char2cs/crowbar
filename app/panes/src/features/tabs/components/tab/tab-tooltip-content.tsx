import { isEditorContent, type PaneContent } from '@/features/panes/types/content/pane-content'

interface TabTooltipContentProps {
  buffer: PaneContent
  displayName: string
  readOnlyReason: string | null
}

export function TabTooltipContent({ buffer, displayName, readOnlyReason }: TabTooltipContentProps) {
  return (
    <>
      <div>{displayName}</div>
      {isEditorContent(buffer) && <div className="text-muted-foreground">{buffer.path}</div>}
      {readOnlyReason && <div className="text-muted-foreground">{readOnlyReason}</div>}
    </>
  )
}
