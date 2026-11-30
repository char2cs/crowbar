export function pressHandledByContent(init: KeyboardEventInit): void {
  const content = document.body.appendChild(document.createElement('div'))
  content.addEventListener('keydown', (event) => event.preventDefault())
  content.dispatchEvent(new KeyboardEvent('keydown', { cancelable: true, bubbles: true, ...init }))
  content.remove()
}
