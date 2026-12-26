const REACT_SCAN_FLAG = 'crowbar:react-scan'

export function enableReactScan(): void {
  if (!import.meta.env.DEV || localStorage.getItem(REACT_SCAN_FLAG) !== '1') return
  void import('react-scan').then(({ scan }) => scan({ enabled: true, log: false }))
}
