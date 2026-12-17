import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { Input } from '@/components/ui/input'

it.each([
  ['base-ui input', false],
  ['native input', true],
])('reports typed text through the %s', async (_name, nativeInput) => {
  const onChange = vi.fn()
  render(<Input aria-label="field" nativeInput={nativeInput} onChange={onChange} />)
  await userEvent.type(screen.getByLabelText('field'), 'ab')
  expect(onChange).toHaveBeenCalledTimes(2)
  expect(screen.getByLabelText('field')).toHaveValue('ab')
})

it('draws the left icon beside the field', () => {
  const Icon = (props: React.SVGProps<SVGSVGElement>) => <svg data-testid="icon" {...props} />
  render(<Input aria-label="field" leftIcon={Icon} />)
  expect(screen.getByTestId('icon')).toHaveAttribute('aria-hidden', 'true')
})

it.each([['sm'], ['default'], ['lg']] as const)('exposes the %s size on its control', (size) => {
  render(<Input aria-label="field" size={size} />)
  expect(screen.getByLabelText('field').closest('[data-slot="input-control"]')).toHaveAttribute(
    'data-size',
    size,
  )
})

it('does not accept typing when disabled', async () => {
  render(<Input aria-label="field" disabled />)
  await userEvent.type(screen.getByLabelText('field'), 'ab')
  expect(screen.getByLabelText('field')).toHaveValue('')
})
