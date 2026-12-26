import { fireEvent, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it } from 'vitest'
import type { PlateElementProps } from 'platejs/react'
import {
  createPlateEditor,
  createPlatePlugin,
  Plate,
  PlateContent,
  PlateElement,
} from 'platejs/react'
import { InlineCombobox } from '@/components/ui/inline-combobox/inline-combobox'
import { InlineComboboxEmpty } from '@/components/ui/inline-combobox/inline-combobox-empty'
import { InlineComboboxInput } from '@/components/ui/inline-combobox/inline-combobox-input'
import { InlineComboboxContent } from '@/components/ui/inline-combobox/inline-combobox-content'
import { InlineComboboxItem } from '@/components/ui/inline-combobox/inline-combobox-item'

const DOCUMENT = [
  {
    type: 'p',
    children: [{ text: '' }, { type: 'test_input', children: [{ text: '' }] }, { text: '' }],
  },
]

function renderParts(
  parts: React.ReactNode,
  props: Partial<React.ComponentProps<typeof InlineCombobox>> = {},
) {
  const TestInput = (elementProps: PlateElementProps) => (
    <PlateElement {...elementProps}>
      <InlineCombobox element={elementProps.element} trigger="/" {...props}>
        {parts}
      </InlineCombobox>
      {elementProps.children}
    </PlateElement>
  )
  const plugin = createPlatePlugin({
    key: 'test_input',
    node: { isElement: true, isInline: true, isVoid: true, component: TestInput },
  })
  const editor = createPlateEditor({
    plugins: [plugin],
    value: DOCUMENT,
  })
  render(
    <Plate editor={editor}>
      <PlateContent />
    </Plate>,
  )
}

const list = (
  <>
    <InlineComboboxInput aria-label="query" />
    <InlineComboboxContent>
      <InlineComboboxEmpty>None</InlineComboboxEmpty>
      <InlineComboboxItem value="first">First</InlineComboboxItem>
      <InlineComboboxItem value="second">Second</InlineComboboxItem>
      <InlineComboboxItem value="third">Third</InlineComboboxItem>
    </InlineComboboxContent>
  </>
)

it('lists its items in a listbox', () => {
  renderParts(list)
  expect(screen.getByRole('listbox')).toContainElement(
    screen.getByRole('option', { name: 'First' }),
  )
})

it.each([
  ['ArrowUp', 0, 'Third'],
  ['ArrowDown', 3, 'First'],
])('wraps the active item with %s after %i steps down to %s', async (key, steps, expected) => {
  renderParts(list)
  await userEvent.click(screen.getByLabelText('query'))
  for (let step = 0; step < steps; step += 1) await userEvent.keyboard('{ArrowDown}')
  fireEvent.keyDown(screen.getByRole('listbox'), { key })
  expect(screen.getByRole('option', { name: expected })).toHaveAttribute('data-active-item', 'true')
})
