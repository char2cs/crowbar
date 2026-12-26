import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it } from 'vitest'
import { createPlateEditor, Plate, PlateContent } from 'platejs/react'
import { CodeBlockKit } from '@/components/editor/plugins/code-block/code-block-kit'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'

const CODE_LINE = { type: 'code_line', children: [{ text: 'plain words' }] }

function renderBlock(lang: string | undefined, readOnly = false) {
  const editor = createPlateEditor({
    plugins: CodeBlockKit,
    value: [{ type: 'code_block', lang, children: [CODE_LINE] }],
  })

  render(
    <TooltipProvider>
      <Plate editor={editor} readOnly={readOnly}>
        <PlateContent readOnly={readOnly} />
      </Plate>
    </TooltipProvider>,
  )

  return editor
}

describe('CodeBlockCombobox', () => {
  it.each([
    ['a language-less block', undefined, 'Plain Text'],
    ['a go block', 'go', 'Go'],
    ['an unknown language', 'brainf', 'brainf'],
  ])('labels the trigger of %s as %s', (_name, lang, label) => {
    renderBlock(lang)

    expect(screen.getByRole('combobox')).toHaveTextContent(label)
  })

  it('shows the language as a plain label, with no picker, when read-only', () => {
    renderBlock('go', true)

    expect(screen.queryByRole('combobox')).toBeNull()
    expect(screen.getByText('Go')).toBeInTheDocument()
  })

  it('narrows the languages to what is typed and says when none match', async () => {
    const user = userEvent.setup()
    renderBlock('go')
    await user.click(screen.getByRole('combobox'))

    const search = await screen.findByPlaceholderText('Search language...')
    fireEvent.change(search, { target: { value: 'typesc' } })

    expect(screen.getAllByRole('option').map((option) => option.textContent)).toEqual([
      'TypeScript',
    ])
    fireEvent.change(search, { target: { value: 'qqqq' } })
    expect(await screen.findByText('No language found.')).toBeInTheDocument()
  })

  it('sets the block language to the chosen entry and closes the picker', async () => {
    const user = userEvent.setup()
    const editor = renderBlock(undefined)
    await user.click(screen.getByRole('combobox'))

    await user.click(await screen.findByRole('option', { name: 'Rust' }))

    expect(editor.children[0]).toMatchObject({ lang: 'rust' })
    await waitFor(() => expect(screen.queryByPlaceholderText('Search language...')).toBeNull())
  })
})
