import { beforeEach, describe, expect, it, vi } from 'vitest'
import { handKeyboard, nothingIn } from '@/features/agent/composer/new-thread-footer/hand-keyboard'
import type { ChoiceEnd } from '@/features/agent/composer/new-thread-footer/choice-end'
import { forgetFooterValues } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import type { SlotField } from '@/sdk/slot/field/slot-field'
import type { SlotFooter } from '@/sdk/slot/footer/slot-footer'

const where: SlotField = { id: 'where', label: 'Where', kind: { kind: 'text' }, required: false }
const name: SlotField = {
  id: 'name',
  label: 'Name',
  kind: { kind: 'text' },
  required: false,
  showIf: ['where', 'new'],
}
const remote: SlotField = {
  id: 'remote',
  label: 'Remote',
  kind: { kind: 'select', value: { kind: 'fromAction', value: 'git.remote' } },
  required: false,
  default: '',
  showIf: ['where', 'import'],
}
const footer: SlotFooter = { extensionId: 'git', fields: [where, name, remote], submit: 's' }
const clicked = vi.fn()

function drawn() {
  const root = document.createElement('div')
  root.innerHTML = `
    <div data-footer-field="git/name"><input aria-label="Name" /></div>
    <div data-footer-field="git/remote"><button aria-expanded="false">Remote</button></div>`
  document.body.replaceChildren(root)
  root.querySelector('button')!.addEventListener('click', clicked)
  return root
}

function choose(value: string, end: ChoiceEnd = 'picked') {
  const onSettled = vi.fn()
  const placed = { footer, field: where }
  handKeyboard({ draftId: 'draft-1', root: drawn(), placed, value, end, onSettled })
  return onSettled
}

beforeEach(() => {
  clicked.mockReset()
  forgetFooterValues('draft-1')
})

describe('handKeyboard', () => {
  it('focuses the field the choice opens', () => {
    const onSettled = choose('new')

    expect(document.activeElement?.getAttribute('aria-label')).toBe('Name')
    expect(onSettled).not.toHaveBeenCalled()
  })

  it('opens the list the choice reveals while nothing is chosen in it', () => {
    choose('import')

    expect(clicked).toHaveBeenCalledOnce()
  })

  it('only focuses that list when the choice was dismissed', () => {
    choose('import', 'dismissed')

    expect(document.activeElement?.textContent).toBe('Remote')
    expect(clicked).not.toHaveBeenCalled()
  })

  it('settles when the choice opens nothing', () => {
    expect(choose('tree')).toHaveBeenCalledOnce()
  })
})

describe('nothingIn', () => {
  it.each([
    ['', true],
    [[], true],
    ['main', false],
    [false, false],
  ])('reads %j as empty: %s', (value, empty) => {
    expect(nothingIn(value)).toBe(empty)
  })
})
