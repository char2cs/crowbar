import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { Label } from '@/components/ui/input/label'

it('labels the control it is bound to', () => {
  render(
    <>
      <Label htmlFor="name">Name</Label>
      <input id="name" />
    </>,
  )
  expect(screen.getByLabelText('Name')).toBeInstanceOf(HTMLInputElement)
})

it.each([
  ['by default', <Label key="a">Caption</Label>, 'LABEL'],
  [
    'through render',
    <Label key="b" render={<span />}>
      Caption
    </Label>,
    'SPAN',
  ],
])('renders its tag %s', (_name, ui, tag) => {
  render(ui)
  const caption = screen.getByText('Caption')
  expect(caption.tagName).toBe(tag)
  expect(caption).toHaveAttribute('data-slot', 'label')
})
