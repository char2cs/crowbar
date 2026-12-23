import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { GitStatusLetter, gitColourOf } from '@/features/window/components/mobile/git-status-letter'

describe('GitStatusLetter', () => {
  it.each([
    ['M', 'warning', 'Modified', 'text-git-modified'],
    ['A', 'positive', 'Added', 'text-git-added'],
    ['U', 'positive', 'Untracked', 'text-git-untracked'],
    ['D', 'negative', 'Deleted', 'text-git-deleted'],
    ['R', 'accent', 'Renamed', 'text-git-renamed'],
    ['!', 'neutral', '!', ''],
  ])('draws %s as develop did', (letter, tone, label, colour) => {
    render(<GitStatusLetter letter={letter} tone={tone} />)
    expect(screen.getByLabelText(label)).toHaveTextContent(letter)
    expect(gitColourOf({ letter, tone })).toBe(colour)
  })
})
