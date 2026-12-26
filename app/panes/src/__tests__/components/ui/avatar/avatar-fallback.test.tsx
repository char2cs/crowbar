import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Avatar } from '@/components/ui/avatar/avatar'
import { AvatarFallback } from '@/components/ui/avatar/avatar-fallback'

describe('AvatarFallback', () => {
  it.each(['AB', 'Z', '?'])('renders the fallback text %s inside its slot', (text) => {
    const { getByText } = render(
      <Avatar>
        <AvatarFallback>{text}</AvatarFallback>
      </Avatar>,
    )

    expect(getByText(text)).toHaveAttribute('data-slot', 'avatar-fallback')
  })
})
