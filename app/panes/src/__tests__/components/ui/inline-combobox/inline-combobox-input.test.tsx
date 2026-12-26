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
import { InlineComboboxInput } from '@/components/ui/inline-combobox/inline-combobox-input'
import { InlineComboboxContent } from '@/components/ui/inline-combobox/inline-combobox-content'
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

async function search(text: string) {
  await userEvent.click(screen.getByLabelText('query'))
  await userEvent.paste(text)
}

function renderInput() {
  renderParts(
    <>
      <InlineComboboxInput aria-label="query" />
      <InlineComboboxContent>
        <InlineComboboxEmpty>None</InlineComboboxEmpty>
      </InlineComboboxContent>
    </>,
  )
}

it('takes typed text as its value', async () => {
  renderInput()
  await search('abc')
  expect(screen.getByLabelText('query')).toHaveValue('abc')
})

it.each([
  ['mirrors the typed text into a hidden sizer', 'abc', 'abc'],
  ['sizes to a zero-width space when empty', '', '\u200b'],
])('%s', async (_name, typed, mirrored) => {
  renderInput()
  if (typed) await search(typed)
  const sizer = screen.getByLabelText('query').previousElementSibling
  expect(sizer).toHaveAttribute('aria-hidden', 'true')
  expect(sizer).toHaveTextContent(mirrored)
})

it('draws the trigger character in front of the field', () => {
  renderInput()
  expect(screen.getByText('/')).toBeInTheDocument()
})
