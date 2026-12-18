'use client'

import { useEffect, useState } from 'react'
import { createPlatePlugin, PlateElement, type PlateElementProps } from 'platejs/react'
import { loadLocalImage, useMarkdownAsset } from './markdown-asset'
import type { MarkdownAssetInfo } from './markdown-asset-info'

export interface MarkdownImageNode {
  type: 'img'
  url?: string
  caption?: Array<{ text?: string }> | string
}

export function captionToAlt(caption: MarkdownImageNode['caption']): string {
  if (Array.isArray(caption)) return caption.map((c) => c?.text ?? '').join('')
  return typeof caption === 'string' ? caption : ''
}

function followImage(
  asset: MarkdownAssetInfo | null,
  url: string,
  setSrc: (src: string) => void,
): (() => void) | undefined {
  if (!asset) {
    setSrc(url)
    return undefined
  }
  const controller = new AbortController()
  void loadLocalImage(asset, url, controller.signal).then((data) => {
    if (!controller.signal.aborted) setSrc(data ?? url)
  })
  return () => controller.abort()
}

export function useResolvedImageSrc(url: string): string {
  const asset = useMarkdownAsset()
  const [resolvedSrc, setResolvedSrc] = useState(url)

  useEffect(() => followImage(asset, url, setResolvedSrc), [asset, url])

  return resolvedSrc
}

function MarkdownImageElement(props: PlateElementProps) {
  const element = props.element as unknown as MarkdownImageNode
  const url = element.url ?? ''
  const alt = captionToAlt(element.caption)
  const resolvedSrc = useResolvedImageSrc(url)

  return (
    <PlateElement {...props} className="inline-block">
      <span contentEditable={false}>
        <img
          src={resolvedSrc}
          alt={alt}
          className="markdown-image inline-block h-auto max-w-full rounded"
        />
      </span>
      {props.children}
    </PlateElement>
  )
}

export const MarkdownImageKit = [
  createPlatePlugin({
    key: 'img',
    node: {
      isElement: true,
      isVoid: true,
      component: MarkdownImageElement,
    },
  }),
]
