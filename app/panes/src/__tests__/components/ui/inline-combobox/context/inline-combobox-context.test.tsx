import { render, renderHook, screen } from '@testing-library/react'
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
import {
  useInlineComboboxContext,
  useRequiredComboboxStore,
} from '@/components/ui/inline-combobox/context/inline-combobox-context'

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

function Probe() {
  const context = useInlineComboboxContext()
  const store = useRequiredComboboxStore()

  return (
    <span data-testid="probe">
      {context.trigger}:{typeof store.getState().open}
    </span>
  )
}

function outcomeOf(hook: () => unknown) {
  vi.spyOn(console, 'error').mockImplementation(() => {})
  try {
    return renderHook(hook).result.current
  } catch (error) {
    return (error as Error).message
  } finally {
    vi.restoreAllMocks()
  }
}

it.each([
  ['the inline context is empty outside a provider', () => useInlineComboboxContext(), null],
  [
    'the store is refused outside an inline combobox',
    () => useRequiredComboboxStore(),
    'Inline combobox parts must render inside <InlineCombobox>',
  ],
])('%s', (_name, hook, expected) => {
  expect(outcomeOf(hook)).toBe(expected)
})

it('shares the trigger and the combobox store with the parts inside', () => {
  renderParts(<Probe />)
  expect(screen.getByTestId('probe')).toHaveTextContent('/:boolean')
})
