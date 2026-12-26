(strokes) => {
  const mounted = document.readyState === 'complete' && !!document.getElementById('root')?.firstElementChild;
  if (!mounted) return false;
  const editable = (target) => !!target && (target.matches('input,textarea') || target.isContentEditable);
  const submitsStroke = (stroke) => !!stroke.text || stroke.key === 'enter' || !!stroke.paste;
  const submitsInput = strokes.some(submitsStroke);
  if (submitsInput && !editable(document.activeElement)) return false;
  const caretWithin = (target) => {
    if (!target.isContentEditable) return true;
    const selection = window.getSelection();
    return !!selection && selection.rangeCount > 0 && target.contains(selection.anchorNode);
  };
  const placeCaret = (target) => {
    const range = document.createRange();
    range.selectNodeContents(target);
    range.collapse(false);
    const selection = window.getSelection();
    selection.removeAllRanges();
    selection.addRange(range);
  };
  if (submitsInput && !caretWithin(document.activeElement)) {
    placeCaret(document.activeElement);
    return false;
  }
  const names = {
    enter: 'Enter', tab: 'Tab', space: ' ', escape: 'Escape', backspace: 'Backspace',
    delete: 'Delete', left: 'ArrowLeft', right: 'ArrowRight', up: 'ArrowUp', down: 'ArrowDown',
    home: 'Home', end: 'End', pageup: 'PageUp', pagedown: 'PageDown',
  };
  const insert = (target, text) => {
    if (target.matches('input,textarea')) {
      target.setRangeText(text, target.selectionStart, target.selectionEnd, 'end');
      target.dispatchEvent(new InputEvent('input', { bubbles: true, data: text, inputType: 'insertText' }));
      return true;
    }
    if (!target.isContentEditable) return false;
    return document.execCommand(text === '\n' ? 'insertParagraph' : 'insertText', false, text);
  };
  const paste = (target, held) => {
    const data = new DataTransfer();
    if (held.bytes) data.items.add(new File([new Uint8Array(held.bytes)], 'pasted', { type: held.mime }));
    else data.setData('text/plain', held.text);
    const event = new ClipboardEvent('paste', { clipboardData: data, bubbles: true, cancelable: true });
    if (target.dispatchEvent(event) && held.text) insert(target, held.text);
  };
  const press = (stroke) => {
    const target = document.activeElement || document.body;
    if (!target.isConnected) return { taken: false, attached: false };
    const init = {
      key: names[stroke.key] || stroke.key,
      bubbles: true,
      cancelable: true,
      composed: true,
      ctrlKey: stroke.control,
      altKey: stroke.alt,
      shiftKey: stroke.shift,
      metaKey: stroke.platform,
    };
    const unhandled = target.dispatchEvent(new KeyboardEvent('keydown', init));
    const taken = !unhandled || (!!stroke.text && insert(target, stroke.text));
    if (stroke.paste && unhandled) paste(target, stroke.paste);
    target.dispatchEvent(new KeyboardEvent('keyup', init));
    return { taken, attached: target.isConnected };
  };
  const results = strokes.map((stroke) => ({ typed: !!stroke.text, ...press(stroke) }));
  return results.every((result) => (!result.typed || result.taken) && result.attached);
}
