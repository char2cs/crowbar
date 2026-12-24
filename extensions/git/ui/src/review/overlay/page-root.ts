const PAGE_ROOT = '.rv-root'

export function pageRoot(): HTMLElement {
  return document.querySelector<HTMLElement>(PAGE_ROOT) ?? document.body
}
