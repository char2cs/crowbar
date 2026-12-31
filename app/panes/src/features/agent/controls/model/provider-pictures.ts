import { useEffect, useState } from 'react'
import type { AgentProvider } from '@/features/agent/api/provider/agent-provider'

const PICTURE_PX = 60
const PNG = 'image/png'
const PNG_PREFIX = `data:${PNG};base64,`

type Pictures = Record<string, string | null>

function pictureOf(image: HTMLImageElement): string | null {
  const canvas = document.createElement('canvas')
  canvas.width = PICTURE_PX
  canvas.height = PICTURE_PX
  const context = canvas.getContext('2d')
  if (!context) return null
  context.drawImage(image, 0, 0, PICTURE_PX, PICTURE_PX)
  return canvas.toDataURL(PNG).slice(PNG_PREFIX.length)
}

function draw(svg: string): Promise<string | null> {
  return new Promise((resolve) => {
    const image = new Image()
    image.onload = () => resolve(pictureOf(image))
    image.onerror = () => resolve(null)
    image.src = `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`
  })
}

async function drawAll(icons: [string, string][]): Promise<Pictures> {
  const drawn = await Promise.all(
    icons.map(async ([id, svg]) => [id, svg ? await draw(svg) : null] as const),
  )
  return Object.fromEntries(drawn)
}

export function useProviderPictures(providers: AgentProvider[]): Pictures {
  const [pictures, setPictures] = useState<Pictures>({})
  const icons = JSON.stringify(providers.map(({ id, icon }) => [id, icon]))
  useEffect(() => {
    const unmounted = new AbortController()
    const keep = (drawn: Pictures) => unmounted.signal.aborted || setPictures(drawn)
    void drawAll(JSON.parse(icons) as [string, string][]).then(keep)
    return () => unmounted.abort()
  }, [icons])
  return pictures
}
