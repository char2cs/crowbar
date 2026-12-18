import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { LinkKit } from '@/components/editor/plugins/inline/link-kit'
import { LinkToolbarButton } from '@/components/ui/link/link-toolbar-button'
import { Toolbar } from '@/components/ui/toolbar/toolbar'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'

const LINK_VALUE = [
  {
    type: 'p',
    children: [
      { text: 'a ' },
      { type: 'a', url: 'https://a.test', children: [{ text: 'link' }] },
      { text: '' },
    ],
  },
]

const inLink = { path: [0, 1, 0], offset: 1 }
const inText = { path: [0, 0], offset: 0 }

function renderButton(point: typeof inLink) {
  const editor = createPlateEditor({
    plugins: LinkKit,
    value: LINK_VALUE,
    selection: { anchor: point, focus: point },
  })
  render(
    <TooltipProvider>
      <Plate editor={editor}>
        <Toolbar>
          <LinkToolbarButton aria-label="Link" />
        </Toolbar>
        <PlateContent />
      </Plate>
    </TooltipProvider>,
  )
}

it.each([
  ['inside a link', inLink, 'true'],
  ['outside a link', inText, 'false'],
])('shows the caret %s as pressed=%s', (_name, point, pressed) => {
  renderButton(point)
  expect(screen.getByRole('button', { name: 'Link' })).toHaveAttribute('aria-pressed', pressed)
})
