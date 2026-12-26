import { render, screen } from '@testing-library/react'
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
import { InlineComboboxGroup } from '@/components/ui/inline-combobox/group/inline-combobox-group'
import { InlineComboboxGroupLabel } from '@/components/ui/inline-combobox/group/inline-combobox-group-label'
import { InlineComboboxInput } from '@/components/ui/inline-combobox/inline-combobox-input'
import { InlineComboboxContent } from '@/components/ui/inline-combobox/inline-combobox-content'
import { InlineComboboxItem } from '@/components/ui/inline-combobox/inline-combobox-item'
import { InlineComboboxEmpty } from '@/components/ui/inline-combobox/inline-combobox-empty'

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

it('names the group it sits in', () => {
  renderParts(
    <>
      <InlineComboboxInput aria-label="query" />
      <InlineComboboxContent>
        <InlineComboboxEmpty>None</InlineComboboxEmpty>
        <InlineComboboxGroup>
          <InlineComboboxGroupLabel>Basic blocks</InlineComboboxGroupLabel>
          <InlineComboboxItem value="heading">Heading</InlineComboboxItem>
        </InlineComboboxGroup>
      </InlineComboboxContent>
    </>,
  )
  expect(screen.getByText('Basic blocks')).toBeVisible()
  expect(screen.getByRole('group', { name: 'Basic blocks' })).toBeInTheDocument()
})
