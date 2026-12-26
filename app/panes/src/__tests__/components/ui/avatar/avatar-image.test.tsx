import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Avatar } from '@/components/ui/avatar/avatar'
import { AvatarImage } from '@/components/ui/avatar/avatar-image'

describe('AvatarImage', () => {
  it.each([['/a.png'], ['/b.png']])('mounts without error for src %s', (src) => {
    const { container } = render(
      <Avatar>
        <AvatarImage src={src} alt="avatar" />
      </Avatar>,
    )

    expect(container.querySelector('[data-slot="avatar"]')).not.toBeNull()
  })
})
