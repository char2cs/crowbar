import { expect, it, vi } from 'vitest'
import { menuPlaceAt } from '@/review/overlay/menu-place'

it('hangs from the page body where there is no review page', () => {
  const trigger = document.createElement('button')
  vi.spyOn(trigger, 'getBoundingClientRect').mockReturnValue(new DOMRect(0, 10, 24, 24))

  const place = menuPlaceAt(trigger)

  expect(place.host).toBe(document.body)
  expect(place.style.top).toBe(34)
})
