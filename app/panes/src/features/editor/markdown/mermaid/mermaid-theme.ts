import { resolveCssVar } from '@/features/editor/palette/resolve-css-color'
import { isDarkMode } from '@/features/editor/palette/use-theme-version'

type Tone = readonly [name: string, light: string, dark: string]

const BACKGROUND: Tone = ['--background', '#faf9f5', '#141413']
const SECONDARY: Tone = ['--secondary', '#ece9df', '#2a2a28']
const FOREGROUND: Tone = ['--foreground', '#141413', '#f5f5f5']
const BORDER: Tone = ['--border', '#e5e3da', '#3a3a38']
const MUTED: Tone = ['--muted', '#f5f4ee', '#242422']
const ACCENT: Tone = ['--accent', '#f5f4ee', '#242422']
const ACCENT_FOREGROUND: Tone = ['--accent-foreground', '#141413', '#f5f5f5']
const MUTED_FOREGROUND: Tone = ['--muted-foreground', '#7c7b74', '#a3a29c']
const CARD: Tone = ['--card', '#ffffff', '#1c1c1a']
const DESTRUCTIVE: Tone = ['--destructive', '#ef4444', '#ef4444']
const DESTRUCTIVE_FOREGROUND: Tone = ['--destructive-foreground', '#ffffff', '#ffffff']

function color([name, light, dark]: Tone): string {
  return resolveCssVar(name) ?? (isDarkMode() ? dark : light)
}

function resolveFontFamily(): string {
  if (typeof document === 'undefined') return 'inherit'
  const probe = document.createElement('span')
  probe.style.fontFamily = 'var(--font-sans)'
  document.body.appendChild(probe)
  const resolved = getComputedStyle(probe).fontFamily
  document.body.removeChild(probe)
  return resolved || 'inherit'
}

export function buildMermaidThemeVariables(): Record<string, string> {
  return {
    background: color(BACKGROUND),
    fontFamily: resolveFontFamily(),
    primaryColor: color(SECONDARY),
    primaryTextColor: color(FOREGROUND),
    primaryBorderColor: color(BORDER),
    secondaryColor: color(MUTED),
    secondaryTextColor: color(FOREGROUND),
    secondaryBorderColor: color(BORDER),
    tertiaryColor: color(ACCENT),
    tertiaryTextColor: color(FOREGROUND),
    tertiaryBorderColor: color(BORDER),
    lineColor: color(MUTED_FOREGROUND),
    textColor: color(FOREGROUND),
    mainBkg: color(CARD),
    nodeTextColor: color(FOREGROUND),
    edgeLabelBackground: color(BACKGROUND),
    clusterBkg: color(MUTED),
    clusterBorder: color(BORDER),
    defaultLinkColor: color(MUTED_FOREGROUND),
    titleColor: color(FOREGROUND),
    errorBkgColor: color(DESTRUCTIVE),
    errorTextColor: color(DESTRUCTIVE_FOREGROUND),
    noteBkgColor: color(ACCENT),
    noteTextColor: color(ACCENT_FOREGROUND),
    noteBorderColor: color(BORDER),
  }
}
