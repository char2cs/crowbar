import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { colorfulMaterialIconTheme } from '@/extensions/icon-themes/builtin/material/colorful-material-theme'
import { nextRegistryChange } from '@/__tests__/__fixtures__/icon-registry'

describe('colorfulMaterialIconTheme folder color', () => {
  it.each([
    ['a closed', false],
    ['an expanded', true],
  ])('colors %s folder gold via the color prop', (_name, expanded) => {
    const { component } = colorfulMaterialIconTheme.getFileIcon(
      'src',
      expanded ? 'folder-open' : 'folder',
    )
    const { container } = render(<>{component}</>)
    expect(container.querySelector('svg')).toHaveAttribute('fill', '#f2c14e')
  })

  it('still keeps a file icon its own original-color svg, untouched', async () => {
    const loaded = nextRegistryChange()
    colorfulMaterialIconTheme.getFileIcon('README.md', 'file')
    await loaded
    const result = colorfulMaterialIconTheme.getFileIcon('README.md', 'file')
    expect(result.component).toBeUndefined()
    expect(result.svg).toBeTruthy()
  })
})
