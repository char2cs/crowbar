export interface PaneSwitchManager {
  showBuffer(paneId: string, uri: string): boolean
  getRawEditor(paneId: string): unknown
}
