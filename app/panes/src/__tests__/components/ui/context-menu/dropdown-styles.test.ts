import { describe, expect, it } from 'vitest'
import {
  dropdownItemClassName,
  dropdownItemVariants,
  dropdownRootVariants,
  dropdownSectionLabelVariants,
  dropdownTriggerClassName,
} from '@/components/ui/context-menu/dropdown-styles'

describe('dropdownTriggerClassName', () => {
  it('differs between the default and the ghost variant', () => {
    expect(dropdownTriggerClassName(undefined, 'ghost')).not.toBe(
      dropdownTriggerClassName(undefined, 'default'),
    )
  })

  it('uses the default variant when none is given', () => {
    expect(dropdownTriggerClassName()).toBe(dropdownTriggerClassName(undefined, 'default'))
  })

  it('appends the caller class', () => {
    expect(dropdownTriggerClassName('mine').split(' ')).toContain('mine')
  })
})

describe('dropdownItemClassName', () => {
  it('matches the base item style without a caller class', () => {
    expect(dropdownItemClassName()).toBe(dropdownItemVariants())
  })

  it('appends the caller class', () => {
    expect(dropdownItemClassName('mine').split(' ')).toContain('mine')
  })
})

describe('dropdownItemVariants', () => {
  it.each([
    ['disabled', { disabled: true }],
    ['focused', { focused: true }],
  ])('styles a %s item apart from a plain one', (_name, variant) => {
    expect(dropdownItemVariants(variant)).not.toBe(dropdownItemVariants())
  })
})

describe('dropdown surfaces', () => {
  it.each([
    ['root', dropdownRootVariants],
    ['section label', dropdownSectionLabelVariants],
  ])('gives the %s a non-empty style', (_name, variants) => {
    expect(variants()).not.toBe('')
  })
})
