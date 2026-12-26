import { useEffect, useState } from 'react'
import type { Dispatch, SetStateAction } from 'react'

interface CustomFontCheck {
  value: string
  resolvedValue: string
  primaryValue: string | undefined
  availableFontFamilies: string[]
}

type FontValidator = (fontFamily: string) => Promise<boolean>

function checkFontInBackground(
  validateFont: FontValidator,
  family: string,
  onResult: Dispatch<SetStateAction<boolean>>,
): () => void {
  let cancelled = false
  void validateFont(family).then((isValid) => !cancelled && onResult(isValid))
  return () => {
    cancelled = true
  }
}

function startCustomFontCheck(
  check: CustomFontCheck,
  validateFont: FontValidator,
  onResult: Dispatch<SetStateAction<boolean>>,
): (() => void) | undefined {
  const { primaryValue, value, resolvedValue, availableFontFamilies } = check
  const needsCheck =
    primaryValue && value === resolvedValue && !availableFontFamilies.includes(resolvedValue)
  if (!needsCheck || !primaryValue) {
    onResult(false)
    return
  }
  return checkFontInBackground(validateFont, primaryValue, onResult)
}

export function useCustomFontValidity(check: CustomFontCheck, validateFont: FontValidator) {
  const [isValid, setIsValid] = useState(false)
  const { value, resolvedValue, primaryValue, availableFontFamilies } = check

  useEffect(
    () =>
      startCustomFontCheck(
        { value, resolvedValue, primaryValue, availableFontFamilies },
        validateFont,
        setIsValid,
      ),
    [availableFontFamilies, primaryValue, resolvedValue, validateFont, value],
  )

  return isValid
}
