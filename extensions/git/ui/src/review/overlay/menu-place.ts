import type { CSSProperties } from 'react'

const PAGE_ROOT = '.rv-root'

export interface MenuPlace {
  host: HTMLElement
  style: CSSProperties
}

export function menuPlaceAt(trigger: HTMLElement): MenuPlace {
  const { top, bottom, right } = trigger.getBoundingClientRect()
  const fromRight = document.documentElement.clientWidth - right
  const isUpperHalf = bottom < window.innerHeight / 2
  return {
    host: trigger.closest<HTMLElement>(PAGE_ROOT) ?? document.body,
    style: isUpperHalf
      ? { top: bottom, right: fromRight }
      : { bottom: window.innerHeight - top, right: fromRight },
  }
}
