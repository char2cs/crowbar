import { render, screen } from '@testing-library/react'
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

async function search(text: string) {
  await userEvent.click(screen.getByLabelText('query'))
  await userEvent.paste(text)
}

const parts = (
  <>
    <InlineComboboxInput aria-label="query" />
    <InlineComboboxContent>
      <InlineComboboxEmpty>Nothing found</InlineComboboxEmpty>
      <InlineComboboxItem value="heading">Heading</InlineComboboxItem>
    </InlineComboboxContent>
  </>
)

it('stays hidden while something matches', async () => {
  renderParts(parts)
  await search('head')
  expect(screen.queryByText('Nothing found')).toBeNull()
})

it('shows its message and keeps the popup open once nothing matches', async () => {
  renderParts(parts)
  await search('zzz')
  expect(screen.getByText('Nothing found')).toBeVisible()
  expect(screen.getByRole('listbox')).toBeInTheDocument()
})
