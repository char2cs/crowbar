export interface IModelLike {
  readonly uri: string
  dispose(): void
  getValue(): string
  getValueLength(): number
  getAlternativeVersionId(): number
  onDidChangeContent(listener: () => void): { dispose(): void }
  replaceAll(text: string): void
  replaceAllKeepingSelections(text: string): void
}
