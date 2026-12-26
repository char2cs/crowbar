import { render, screen, waitFor } from '@testing-library/react'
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
import { InlineComboboxContent } from '@/components/ui/inline-combobox/inline-combobox-content'
import { InlineComboboxEmpty } from '@/components/ui/inline-combobox/inline-combobox-empty'
import { InlineComboboxInput } from '@/components/ui/inline-combobox/inline-combobox-input'
import { InlineComboboxItem } from '@/components/ui/inline-combobox/inline-combobox-item'

const DOCUMENT = [
  {
    type: 'p',
    children: [{ text: '' }, { type: 'test_input', children: [{ text: '' }] }, { text: '' }],
  },
]

function harness(props: Partial<React.ComponentProps<typeof InlineCombobox>>) {
  const TestInput = (elementProps: PlateElementProps) => (
    <PlateElement {...elementProps}>
      <InlineCombobox element={elementProps.element} trigger="/" {...props}>
        <InlineComboboxInput aria-label="query" />
        <InlineComboboxContent>
          <InlineComboboxEmpty>No results</InlineComboboxEmpty>
          <InlineComboboxItem value="heading">Heading</InlineComboboxItem>
          <InlineComboboxItem value="table">Table</InlineComboboxItem>
        </InlineComboboxContent>
      </InlineCombobox>
      {elementProps.children}
    </PlateElement>
  )

  return createPlatePlugin({
    key: 'test_input',
    node: { isElement: true, isInline: true, isVoid: true, component: TestInput },
  })
}

function renderCombobox(props: Partial<React.ComponentProps<typeof InlineCombobox>> = {}) {
  const editor = createPlateEditor({
    plugins: [harness(props)],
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

it('lists every item before anything is typed', () => {
  renderCombobox()
  expect(screen.getAllByRole('option').map((option) => option.textContent)).toEqual([
    'Heading',
    'Table',
  ])
})

it('activates the first item once the items are listed', async () => {
  renderCombobox()
  await waitFor(() =>
    expect(screen.getAllByRole('option')[0]).toHaveAttribute('data-active-item', 'true'),
  )
})

it('moves the active item to the first match when the search narrows the items', async () => {
  renderCombobox()
  await search('tab')
  expect(screen.getByRole('option', { name: 'Table' })).toHaveAttribute('data-active-item', 'true')
})

it('narrows the items to the typed search', async () => {
  renderCombobox()
  await search('tab')
  expect(screen.getAllByRole('option').map((option) => option.textContent)).toEqual(['Table'])
})

it('shows the empty message when nothing matches', async () => {
  renderCombobox()
  await search('zzz')
  expect(screen.queryAllByRole('option')).toEqual([])
  expect(screen.getByText('No results')).toBeInTheDocument()
})

it('reports the typed text through setValue', async () => {
  const setValue = vi.fn()
  renderCombobox({ setValue })
  await search('h')
  expect(setValue).toHaveBeenLastCalledWith('h')
})

it.each([
  ['', 0],
  ['tab', 2],
])('with controlled value %j and hideWhenNoValue it lists %i items', (value, count) => {
  renderCombobox({ hideWhenNoValue: true, value })
  expect(screen.queryAllByRole('option')).toHaveLength(count)
})

it.each([
  [true, 1],
  [false, 0],
])('with showTrigger %s it draws the trigger character %i times', (showTrigger, count) => {
  renderCombobox({ showTrigger })
  expect(screen.queryAllByText('/')).toHaveLength(count)
})
