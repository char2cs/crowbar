import { describe, expect, it } from 'vitest'
import remarkMdx from '@/lib/stubs/remark-mdx'

describe('remark-mdx stub', () => {
  it.each([
    { name: 'refuses to run as a plugin', message: 'MDX is not supported in Crowbar markdown' },
  ])('$name', ({ message }) => {
    expect(() => remarkMdx()).toThrow(message)
  })
})
