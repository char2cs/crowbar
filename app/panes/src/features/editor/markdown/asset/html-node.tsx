'use client'

import { useEffect, useRef, type Ref } from 'react'
import DOMPurify from 'dompurify'
import { createPlatePlugin, PlateElement, type PlateElementProps } from 'platejs/react'
import { handleMarkdownAnchorClick, useLinkWorkspace } from '@/lib/markdown/markdown-link'
import { loadLocalImage, useMarkdownAsset } from './markdown-asset'
import type { MarkdownAssetInfo } from './markdown-asset-info'

const HTML_BLOCK_POLICY = {
  USE_PROFILES: { html: true },
  FORBID_TAGS: ['style', 'form', 'input', 'button', 'textarea', 'select', 'option', 'map', 'area'],
  FORBID_ATTR: ['style', 'class', 'action', 'formaction'],
}

function hydrateImages(el: HTMLElement, asset: MarkdownAssetInfo): () => void {
  const controller = new AbortController()
  const { signal } = controller
  const assign = (img: HTMLImageElement, url: string | null) => {
    if (url && !signal.aborted) img.src = url
  }
  for (const img of Array.from(el.querySelectorAll('img'))) {
    const src = img.getAttribute('src')
    if (src) void loadLocalImage(asset, src, signal).then((url) => assign(img, url))
  }
  return () => controller.abort()
}

function routeAnchorClicks(el: HTMLElement, linkWorkspace: string | null): () => void {
  const onClick = (e: MouseEvent) => {
    const anchor = (e.target as HTMLElement | null)?.closest('a')
    if (anchor) handleMarkdownAnchorClick(e, anchor.getAttribute('href'), linkWorkspace)
  }
  el.addEventListener('click', onClick)
  return () => el.removeEventListener('click', onClick)
}

function HtmlElement(props: PlateElementProps) {
  const element = props.element as unknown as { html?: string; inline?: boolean; preview?: string }
  const { inline, preview: raw = element.html ?? '' } = element
  const Box = inline ? 'span' : 'div'
  const clean = DOMPurify.sanitize(raw, HTML_BLOCK_POLICY)

  const asset = useMarkdownAsset()
  const linkWorkspace = useLinkWorkspace()
  const ref = useRef<HTMLDivElement>(null)

  useEffect(() => {
    const el = ref.current
    return el && asset ? hydrateImages(el, asset) : undefined
  }, [clean, asset])

  useEffect(() => {
    const el = ref.current
    return el ? routeAnchorClicks(el, linkWorkspace) : undefined
  }, [linkWorkspace])

  return (
    <PlateElement {...props} as={Box}>
      <Box
        ref={ref as Ref<HTMLDivElement>}
        className="markdown-html-block"
        contentEditable={false}
        dangerouslySetInnerHTML={{ __html: clean }}
      />
      {props.children}
    </PlateElement>
  )
}

export const HtmlKit = [
  createPlatePlugin({
    key: 'html',
    node: {
      isElement: true,
      isVoid: true,
      component: HtmlElement,
    },
  }).overrideEditor(({ api: { isInline } }) => ({
    api: {
      isInline: (element) => (element.type === 'html' && !!element.inline) || isInline(element),
    },
  })),
]
