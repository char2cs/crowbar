import React from 'react'
import { SettingsCard } from '@/features/settings/components/form/settings-card'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { Label } from '@/components/ui/input/label'
import { cn } from '@/lib/styling/class-names'

type RowVisibilityReporter = (rowId: string, visible: boolean | null) => void

export const SectionRowVisibilityContext = React.createContext<RowVisibilityReporter | null>(null)

interface SectionProps {
  title: string
  description?: string
  children: React.ReactNode
  className?: string
  plain?: boolean
}

function countVisible(rows: Map<string, boolean>): number {
  return Array.from(rows.values()).filter(Boolean).length
}

function applyRowVisibility(rows: Map<string, boolean>, rowId: string, visible: boolean | null) {
  if (visible === null) {
    rows.delete(rowId)
    return
  }
  rows.set(rowId, visible)
}

function useRowVisibility() {
  const rowVisibilityRef = React.useRef(new Map<string, boolean>())
  const [visibleRowCount, setVisibleRowCount] = React.useState(0)

  const reportRowVisibility = React.useCallback<RowVisibilityReporter>((rowId, visible) => {
    applyRowVisibility(rowVisibilityRef.current, rowId, visible)
    setVisibleRowCount(countVisible(rowVisibilityRef.current))
  }, [])

  return { reportRowVisibility, visibleRowCount }
}

function SectionHeader({ title, description }: Pick<SectionProps, 'title' | 'description'>) {
  return (
    <div className="settings-section-header mb-2 px-1 py-1.5">
      <Label className="font-heading text-[length:var(--settings-section-title,32px)] text-foreground sm:text-[length:var(--settings-section-title,32px)]">
        {title}
      </Label>
      {description && <p className="ui-font ui-text-sm text-muted-foreground">{description}</p>}
    </div>
  )
}

export default function SettingsSection({
  title,
  description,
  children,
  className,
  plain,
}: SectionProps) {
  const isSearchActive = useSettingsStore((state) => state.search.query.trim().length > 0)
  const { reportRowVisibility, visibleRowCount } = useRowVisibility()
  const isHiddenBySearch = isSearchActive && visibleRowCount === 0

  return (
    <SectionRowVisibilityContext.Provider value={reportRowVisibility}>
      <section
        hidden={isHiddenBySearch}
        className={cn('px-1 py-0.5 first:[&>.settings-section-header]:hidden', className)}
        data-settings-section={title}
      >
        <SectionHeader title={title} description={description} />
        {plain ? (
          <div className="space-y-2">{children}</div>
        ) : (
          <SettingsCard>{children}</SettingsCard>
        )}
      </section>
    </SectionRowVisibilityContext.Provider>
  )
}
