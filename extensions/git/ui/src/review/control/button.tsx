import type { ButtonHTMLAttributes } from 'react'
import { classNames } from './class-names'

type ButtonVariant = 'default' | 'outline' | 'ghost' | 'secondary' | 'destructive' | 'link'

type ButtonSize = 'md' | 'sm' | 'xs' | 'icon' | 'icon-sm' | 'icon-xs'

interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant
  size?: ButtonSize
  pill?: boolean
  tooltip?: string
}

export function Button({
  variant = 'default',
  size = 'md',
  pill,
  tooltip,
  className,
  type = 'button',
  ...rest
}: ButtonProps) {
  const classes = classNames(
    'rv-button',
    `rv-button-${variant}`,
    `rv-button-${size}`,
    pill && 'rv-pill',
    className,
  )
  return <button type={type} title={tooltip} className={classes} {...rest} />
}
