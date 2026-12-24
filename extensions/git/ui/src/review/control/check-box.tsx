import { Check, Minus } from '@phosphor-icons/react'
import { useCallback, type InputHTMLAttributes } from 'react'
import '@/review/control/check-box.css'

const MARK_PX = 12

interface CheckBoxProps extends Omit<InputHTMLAttributes<HTMLInputElement>, 'type'> {
  checked: boolean
  mixed?: boolean
}

export function CheckBox({ checked, mixed = false, ...input }: CheckBoxProps) {
  const indeterminate = useCallback(
    (box: HTMLInputElement | null) => {
      if (box) box.indeterminate = mixed
    },
    [mixed],
  )
  return (
    <span className="ck">
      <input ref={indeterminate} type="checkbox" checked={checked} {...input} />
      {checked && <Check data-mark="check" size={MARK_PX} weight="bold" aria-hidden />}
      {mixed && !checked && <Minus data-mark="mixed" size={MARK_PX} aria-hidden />}
    </span>
  )
}
