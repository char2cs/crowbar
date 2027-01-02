import { CaretDown, CaretRight } from '@phosphor-icons/react'
import type { ReactNode } from 'react'

interface PhoneSectionProps {
  title: string
  open: boolean
  onToggle(): void
  children: ReactNode
}

export function PhoneSection({ title, open, onToggle, children }: PhoneSectionProps) {
  const Caret = open ? CaretDown : CaretRight
  return (
    <section className="ph-section">
      <button type="button" className="ph-head" aria-expanded={open} onClick={onToggle}>
        <span>{title}</span>
        <Caret size="1em" className="ch-glyph" aria-hidden />
      </button>
      {open && <div className="ph-body">{children}</div>}
    </section>
  )
}
