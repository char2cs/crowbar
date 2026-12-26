import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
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

async function search(text: string) {
  await userEvent.click(screen.getByLabelText('query'))
  await userEvent.paste(text)
}

function renderItems(
  props: Partial<React.ComponentProps<typeof InlineCombobox>> = {},
  onClick = vi.fn(),
) {
  renderParts(
    <>
      <InlineComboboxInput aria-label="query" />
      <InlineComboboxContent>
        <InlineComboboxEmpty>None</InlineComboboxEmpty>
        <InlineComboboxItem value="heading" keywords={['title']} onClick={onClick}>
          Heading
        </InlineComboboxItem>
        <InlineComboboxItem value="table" label="Grid">
          Table
        </InlineComboboxItem>
      </InlineComboboxContent>
    </>,
    props,
  )
}

const optionNames = () => screen.queryAllByRole('option').map((option) => option.textContent)

it.each([
  ['title', ['Heading']],
  ['grid', ['Table']],
  ['tab', ['Table']],
  ['zzz', []],
])('matches %j against value, keywords and label', async (text, expected) => {
  renderItems()
  await search(text)
  expect(optionNames()).toEqual(expected)
})

it('lists every item when filtering is turned off', async () => {
  renderItems({ filter: false })
  await search('zzz')
  expect(optionNames()).toEqual(['Heading', 'Table'])
})

it('hands the item to a custom filter', async () => {
  const filter = vi.fn(({ value }: { value: string }) => value === 'table')
  renderItems({ filter })
  await search('x')
  expect(optionNames()).toEqual(['Table'])
})

it('reports a click on an item', async () => {
  const onClick = vi.fn()
  renderItems({}, onClick)
  await userEvent.click(screen.getByRole('option', { name: 'Heading' }))
  expect(onClick).toHaveBeenCalledOnce()
})
