const EDITOR_CSS = `
  .editor-container {
    scrollbar-width: none;
    -ms-overflow-style: none;
    will-change: auto;
  }
  .editor-container::-webkit-scrollbar {
    display: none;
  }

  input[type="text"]:focus {
    outline: none !important;
    box-shadow: none !important;
    border: none !important;
  }

  .find-bar input:focus {
    outline: none !important;
    box-shadow: none !important;
    border: none !important;
    ring: none !important;
  }

  .find-bar {
    border-radius: 0 !important;
  }

  .find-bar input {
    border-radius: 0 !important;
  }

  .find-bar button {
    border-radius: 0 !important;
  }
`

export function EditorStylesheet() {
  return <style>{EDITOR_CSS}</style>
}
