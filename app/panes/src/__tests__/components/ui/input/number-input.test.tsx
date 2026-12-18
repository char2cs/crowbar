import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import NumberInput from '@/components/ui/input/number-input'

const field = () => screen.getByRole('textbox')

it('shows its starting value', () => {
  render(<NumberInput value={5} />)
  expect(field()).toHaveValue('5')
})

it.each([
  ['Increase value', 6],
  ['Decrease value', 4],
])('reports the stepped value from the %s button', async (label, expected) => {
  const onChange = vi.fn()
  render(<NumberInput value={5} onChange={onChange} />)
  await userEvent.click(screen.getByRole('button', { name: label }))
  expect(onChange).toHaveBeenCalledWith(expected)
  expect(field()).toHaveValue(String(expected))
})

it.each([
  ['{ArrowUp}', '6'],
  ['{ArrowDown}', '4'],
])('steps with %s inside the field', async (key, expected) => {
  render(<NumberInput value={5} />)
  await userEvent.click(field())
  await userEvent.keyboard(key)
  expect(field()).toHaveValue(expected)
})

it('steps by the step prop and keeps its precision', async () => {
  render(<NumberInput value={1} step={0.25} />)
  await userEvent.click(screen.getByRole('button', { name: 'Increase value' }))
  expect(field()).toHaveValue('1.25')
})

it.each([
  ['Increase value', 10],
  ['Decrease value', 1],
])('stops the %s button at the limit %i', async (label, limit) => {
  const onChange = vi.fn()
  render(<NumberInput value={limit} min={1} max={10} onChange={onChange} />)
  expect(screen.getByRole('button', { name: label })).toBeDisabled()
})

it('clamps a typed value into range when the field loses focus', async () => {
  const onChange = vi.fn()
  render(<NumberInput value={5} min={1} max={10} onChange={onChange} />)
  await userEvent.clear(field())
  await userEvent.type(field(), '99')
  await userEvent.tab()
  expect(field()).toHaveValue('10')
  expect(onChange).toHaveBeenLastCalledWith(10)
})

it.each([[''], ['-']])('treats %j as zero when the field loses focus', async (entry) => {
  render(<NumberInput value={5} />)
  await userEvent.clear(field())
  if (entry) await userEvent.type(field(), entry)
  await userEvent.tab()
  expect(field()).toHaveValue('0')
})

it('does not step when disabled', async () => {
  render(<NumberInput value={5} disabled />)
  expect(screen.getByRole('button', { name: 'Increase value' })).toBeDisabled()
  expect(screen.getByRole('button', { name: 'Decrease value' })).toBeDisabled()
})

it('lets a key handler claim the arrow key first', async () => {
  render(<NumberInput value={5} onKeyDown={(event) => event.preventDefault()} />)
  await userEvent.click(field())
  await userEvent.keyboard('{ArrowUp}')
  expect(field()).toHaveValue('5')
})

it('follows a new value prop', () => {
  const { rerender } = render(<NumberInput value={5} />)
  rerender(<NumberInput value={8} />)
  expect(field()).toHaveValue('8')
})
