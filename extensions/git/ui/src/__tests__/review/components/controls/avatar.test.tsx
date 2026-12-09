import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Avatar } from '@/review/components/controls/avatar'

describe('Avatar', () => {
  it('shows the picture of the author when it has a data url', () => {
    render(<Avatar name="Ada" src="data:image/png;base64,AAAA" />)

    expect(screen.getByRole('img', { name: 'Ada' }).getAttribute('src')).toBe(
      'data:image/png;base64,AAAA',
    )
  })

  it.each([
    { name: 'ada', src: null, initials: 'AD' },
    { name: '', src: undefined, initials: 'U' },
  ])('falls back to the initials "$initials" without a picture', ({ name, src, initials }) => {
    render(<Avatar name={name} src={src} />)

    expect(screen.queryByRole('img')).toBeNull()
    expect(screen.getByText(initials)).toBeTruthy()
  })

  it('falls back to the initials when the picture fails to load', () => {
    render(<Avatar name="Grace" src="data:image/png;base64,broken" />)

    fireEvent.error(screen.getByRole('img', { name: 'Grace' }))

    expect(screen.queryByRole('img')).toBeNull()
    expect(screen.getByText('GR')).toBeTruthy()
  })
})
