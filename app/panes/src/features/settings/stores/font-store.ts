import { create } from 'zustand'
import { immer } from 'zustand/middleware/immer'
import { BUNDLED_FONTS } from '@/features/settings/config/bundled-fonts'
import type { FontInfo } from '@/features/settings/stores/types/font-info'
import { createSelectors } from '@/lib/store/zustand-selectors'

interface FontState {
  availableFonts: FontInfo[]
  monospaceFonts: FontInfo[]
  actions: FontActions
}

interface FontActions {
  loadAvailableFonts: () => Promise<void>
  loadMonospaceFonts: () => Promise<void>
  refreshAvailableFonts: () => Promise<void>
  refreshMonospaceFonts: () => Promise<void>
  validateFont: (fontFamily: string) => Promise<boolean>
}

type FontSet = (recipe: (state: FontState) => void) => void
type FontGet = () => FontState

const FONT_CACHE_KEY = 'crowbar_font_cache:v1'
const FONT_CACHE_EXPIRY = 24 * 60 * 60 * 1000

interface FontCache {
  availableFonts: FontInfo[]
  monospaceFonts: FontInfo[]
  timestamp: number
}

const readFreshFontCache = (): FontCache | null => {
  const cached = localStorage.getItem(FONT_CACHE_KEY)
  if (!cached) return null

  const cache: FontCache = JSON.parse(cached)
  if (Date.now() - cache.timestamp <= FONT_CACHE_EXPIRY) return cache

  localStorage.removeItem(FONT_CACHE_KEY)
  return null
}

const loadFontsFromCache = (): FontCache | null => {
  try {
    return readFreshFontCache()
  } catch (error) {
    console.error('Failed to load fonts from cache:', error)
    localStorage.removeItem(FONT_CACHE_KEY)
    return null
  }
}

const buildFontCache = (availableFonts: FontInfo[], monospaceFonts: FontInfo[]): FontCache => ({
  availableFonts,
  monospaceFonts,
  timestamp: Date.now(),
})

const saveFontsToCache = (availableFonts: FontInfo[], monospaceFonts: FontInfo[]) => {
  try {
    const cache = buildFontCache(availableFonts, monospaceFonts)
    localStorage.setItem(FONT_CACHE_KEY, JSON.stringify(cache))
  } catch (error) {
    console.error('Failed to save fonts to cache:', error)
  }
}

function initialFonts(): Pick<FontState, 'availableFonts' | 'monospaceFonts'> {
  const cache = loadFontsFromCache()
  return {
    availableFonts: cache?.availableFonts ?? [],
    monospaceFonts: cache?.monospaceFonts ?? [],
  }
}

function storeAvailableFonts(set: FontSet): void {
  const monospaceFonts = BUNDLED_FONTS.filter((font) => font.is_monospace)

  set((state) => {
    state.availableFonts = BUNDLED_FONTS
    state.monospaceFonts = monospaceFonts
  })

  saveFontsToCache(BUNDLED_FONTS, monospaceFonts)
}

function storeMonospaceFonts(set: FontSet, get: FontGet): void {
  const fonts = BUNDLED_FONTS.filter((font) => font.is_monospace)

  set((state) => {
    state.monospaceFonts = fonts
  })

  const updatedState = get()
  if (updatedState.availableFonts.length > 0) saveFontsToCache(updatedState.availableFonts, fonts)
}

function createFontActions(set: FontSet, get: FontGet): FontActions {
  const refreshAvailableFonts = async () => storeAvailableFonts(set)
  const refreshMonospaceFonts = async () => storeMonospaceFonts(set, get)
  const loadAvailableFonts = async () => {
    if (get().availableFonts.length > 1) return
    await refreshAvailableFonts()
  }
  const loadMonospaceFonts = async () => {
    if (get().monospaceFonts.length > 0) return
    await refreshMonospaceFonts()
  }
  return {
    loadAvailableFonts,
    loadMonospaceFonts,
    refreshAvailableFonts,
    refreshMonospaceFonts,
    validateFont: async () => true,
  }
}

export const useFontStore = createSelectors(
  create<FontState>()(
    immer((set, get) => ({
      ...initialFonts(),
      actions: createFontActions(set, get),
    })),
  ),
)
