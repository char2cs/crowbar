import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { createStaticEditor, PlateStatic } from 'platejs/static'
import { CalloutKitStatic } from '@/components/editor/plugins/insert/callout-kit-static'

function renderStatic(element: Record<string, unknown>) {
  const editor = createStaticEditor({
    plugins: CalloutKitStatic,
    value: [{ type: 'callout', ...element, children: [{ text: 'Mind the gap' }] }],
  })

  return render(<PlateStatic editor={editor} />)
}

describe('CalloutElementStatic', () => {
  it.each([
    ['its own icon', { icon: '🔥' }, '🔥'],
    ['the default icon when none is set', {}, '💡'],
  ])('shows %s beside the text', (_name, element, icon) => {
    const { getByText } = renderStatic(element)

    expect(getByText(icon)).toBeInTheDocument()
    expect(getByText('Mind the gap')).toBeInTheDocument()
  })

  it('paints the callout with its background colour', () => {
    const { getByText } = renderStatic({ backgroundColor: 'rgb(255, 0, 0)' })

    expect(getByText('Mind the gap').closest('[data-slate-node="element"]')).toHaveStyle({
      backgroundColor: 'rgb(255, 0, 0)',
    })
  })
})
