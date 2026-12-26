export class SendMemo {
  private draft = ''
  private sent = ''

  resolve(draft: string, derive: (draft: string) => string): string {
    if (this.draft === draft) return this.sent
    this.sent = derive(draft)
    this.draft = draft
    return this.sent
  }
}
