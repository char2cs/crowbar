'use client'

import * as React from 'react'

import { CheckIcon, CopyIcon } from '@phosphor-icons/react'

import { Button } from '@/components/ui/button/button'

const COPIED_RESET_MS = 2000

type CopyButtonProps = { value: (() => string) | string } & Omit<
  React.ComponentProps<typeof Button>,
  'value'
>

export function CopyButton({ value, ...props }: CopyButtonProps) {
  const [hasCopied, setHasCopied] = React.useState(false)

  React.useEffect(() => {
    const timeoutId = window.setTimeout(() => setHasCopied(false), COPIED_RESET_MS)

    return () => window.clearTimeout(timeoutId)
  }, [hasCopied])

  const copy = () => {
    void navigator.clipboard.writeText(typeof value === 'function' ? value() : value)
    setHasCopied(true)
  }

  return (
    <Button onClick={copy} {...props}>
      <span className="sr-only">Copy</span>
      {hasCopied ? <CheckIcon className="!size-3" /> : <CopyIcon className="!size-3" />}
    </Button>
  )
}
