import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { CalloutKit } from '@/components/editor/plugins/insert/callout-kit'

function renderCallout(element: Record<string, unknown>) {
  const editor = createPlateEditor({
    plugins: CalloutKit,
    value: [{ type: 'callout', ...element, children: [{ text: 'Mind the gap' }] }],
  })

  return render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  )
}

describe('CalloutElement', () => {
  it.each([
    ['its own icon', { icon: '🔥' }, '🔥'],
    ['the default icon when none is set', {}, '💡'],
  ])('shows %s on the icon control', (_name, element, icon) => {
    renderCallout(element)

    expect(screen.getByRole('button', { name: icon })).toBeInTheDocument()
    expect(screen.getByText('Mind the gap')).toBeInTheDocument()
  })

  it('paints the callout with its background colour', () => {
    renderCallout({ backgroundColor: 'rgb(255, 0, 0)' })

    expect(screen.getByText('Mind the gap').closest('[data-slate-node="element"]')).toHaveStyle({
      backgroundColor: 'rgb(255, 0, 0)',
    })
  })

  it('marks the callout as opening the block context menu', () => {
    renderCallout({})

    expect(
      screen
        .getByText('Mind the gap')
        .closest('[data-slate-node="element"]')
        ?.getAttribute('data-plate-open-context-menu'),
    ).toBe('true')
  })
})
