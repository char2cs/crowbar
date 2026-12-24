import type { CSSProperties } from 'react'
import { pageRoot } from './page-root'

export interface MenuPlace {
  host: HTMLElement
  style: CSSProperties
}

export function menuPlaceAt(trigger: HTMLElement): MenuPlace {
  const { top, bottom, right } = trigger.getBoundingClientRect()
  const fromRight = document.documentElement.clientWidth - right
  const isUpperHalf = bottom < window.innerHeight / 2
  return {
    host: pageRoot(),
    style: isUpperHalf
      ? { top: bottom, right: fromRight }
      : { bottom: window.innerHeight - top, right: fromRight },
  }
}
