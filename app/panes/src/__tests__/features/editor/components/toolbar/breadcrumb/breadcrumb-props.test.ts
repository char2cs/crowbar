import type { ReactNode } from 'react'
import { describe, expectTypeOf, it } from 'vitest'
import type { BreadcrumbProps } from '@/features/editor/components/toolbar/breadcrumb/breadcrumb-props'

describe('BreadcrumbProps', () => {
  it('has only optional members', () => {
    expectTypeOf<Record<never, never>>().toExtend<BreadcrumbProps>()
  })

  it('accepts nodes for the left and right slots', () => {
    expectTypeOf<BreadcrumbProps['rightContent']>().toEqualTypeOf<ReactNode>()
    expectTypeOf<BreadcrumbProps['extraLeftContent']>().toEqualTypeOf<ReactNode>()
  })
})
