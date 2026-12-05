import { ESLint } from 'eslint'
import { describe, expect, it } from 'vitest'

const eslint = new ESLint({ cwd: process.cwd() })

async function titled(code: string): Promise<boolean> {
  const [result] = await eslint.lintText(code, { filePath: 'src/features/probe/probe.tsx' })
  return result.messages.some((m) => m.ruleId === 'no-restricted-syntax' && /title/.test(m.message))
}

describe('native tooltip lint rule', () => {
  it.each([
    ['a host element', '<button title="Close" />'],
    ['a host element with an expression', '<div title={name}>x</div>'],
    ['an svg host element', '<svg title="x" />'],
    ['a primitive that forwards it to the DOM', '<Button title="Close" />'],
    ['a menu trigger', '<DropdownMenuTrigger title="More" />'],
  ])('forbids a title attribute on %s', async (_name, jsx) => {
    expect(await titled(`export const probe = ${jsx}`)).toBe(true)
  })

  it.each([
    ['an svg <title> child', '<svg><title>Closed</title></svg>'],
    ['a component whose title is its own prop', '<Section title="Git" />'],
    ['an accessible name', '<button aria-label="Close" />'],
  ])('allows %s', async (_name, jsx) => {
    expect(await titled(`export const probe = ${jsx}`)).toBe(false)
  })
})
