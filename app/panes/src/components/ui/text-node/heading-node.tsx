'use client'

import type { PlateElementProps } from 'platejs/react'

import { type VariantProps, cva } from 'class-variance-authority'
import { PlateElement } from 'platejs/react'

type HeadingVariant = NonNullable<VariantProps<typeof headingVariants>['variant']>

const headingVariants = cva(
  'relative mb-1 data-[nav-target=true]:rounded-md data-[nav-target=true]:bg-(--color-highlight)',
  {
    variants: {
      variant: {
        h1: 'mt-[1.6em] pb-1 font-normal font-heading text-4xl',
        h2: 'mt-[1.4em] pb-px font-heading font-normal text-2xl tracking-tight',
        h3: 'mt-[1em] pb-px font-heading font-normal text-xl tracking-tight',
        h4: 'mt-[0.75em] font-heading font-normal text-lg tracking-tight',
        h5: 'mt-[0.75em] font-semibold text-lg tracking-tight',
        h6: 'mt-[0.75em] font-semibold text-base tracking-tight',
      },
    },
  },
)

function createHeadingElement(variant: HeadingVariant) {
  return function HeadingElement(props: PlateElementProps) {
    return (
      <PlateElement as={variant} className={headingVariants({ variant })} {...props}>
        {props.children}
      </PlateElement>
    )
  }
}

export const H1Element = createHeadingElement('h1')
export const H2Element = createHeadingElement('h2')
export const H3Element = createHeadingElement('h3')
export const H4Element = createHeadingElement('h4')
export const H5Element = createHeadingElement('h5')
export const H6Element = createHeadingElement('h6')
