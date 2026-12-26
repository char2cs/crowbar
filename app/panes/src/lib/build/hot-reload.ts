interface HotContext {
  dispose(callback: () => void): void
}

export function disposeOnHotReload(hot: HotContext | undefined, stop: () => void): void {
  hot?.dispose(stop)
}
