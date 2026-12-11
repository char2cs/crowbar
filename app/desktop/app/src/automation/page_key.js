(strokes) => {
  const mounted = document.readyState === 'complete' && !!document.getElementById('root')?.firstElementChild;
  if (!mounted) return false;
  const editable = (target) => !!target && (target.matches('input,textarea') || target.isContentEditable);
  const submitsStroke = (stroke) => !!stroke.text || stroke.key === 'enter';
  const submitsInput = strokes.some(submitsStroke);
  if (submitsInput && !editable(document.activeElement)) return false;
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
    target.dispatchEvent(new KeyboardEvent('keyup', init));
    return { taken, attached: target.isConnected };
  };
  const results = strokes.map((stroke) => ({ typed: !!stroke.text, submits: submitsStroke(stroke), ...press(stroke) }));
  return results.every((result) => (!result.typed || result.taken) && (!result.submits || result.attached));
}
