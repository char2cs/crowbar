import { globSync, rmSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { REPO_ROOT } from '../../lib/instance.mjs'
import { tool } from './tool.mjs'

const MOBILE = join(REPO_ROOT, 'app/mobile')
const BUILT = join(MOBILE, 'xcode/build')
const PRODUCTS = 'Build/Products'
const APP = 'Release-iphonesimulator/Crowbar.app'
const RUN = 'Flows_*.xctestrun'

export async function buildApp() {
  for (const old of globSync(join(BUILT, PRODUCTS, RUN))) rmSync(old)
  await tool('make', ['flows'], { cwd: MOBILE })
  return takeApp(join(BUILT, PRODUCTS))
}

export function takeApp(folder) {
  const products = resolve(folder)
  const [run] = globSync(join(products, RUN))
  const [app] = globSync(join(products, APP))
  if (run && app) return { app, run }
  throw new Error(`${products} holds no built app with its driver (${RUN} and ${APP})`)
}
