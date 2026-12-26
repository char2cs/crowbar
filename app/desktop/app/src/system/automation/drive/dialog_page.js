(wanted) => {
  const pressable =
    'button, a[href], input, textarea, select, [contenteditable="true"], [role="button"], ' +
    '[role="menuitem"], [role="menuitemradio"], [role="menuitemcheckbox"], [role="option"], ' +
    '[role="switch"], [role="tab"], [role="radio"], [role="checkbox"]';
  const shown = (element) =>
    element.getClientRects().length > 0 &&
    !element.closest('[inert]') &&
    !element.matches(':disabled') &&
    element.getAttribute('aria-disabled') !== 'true';
  const nameOf = (element) =>
    element.getAttribute('data-testid') ||
    element.getAttribute('aria-label') ||
    element.getAttribute('title') ||
    element.textContent.trim();
  const offered = [...document.querySelectorAll(pressable)].filter(shown);
  if (wanted === null) return offered.map(nameOf).filter((name) => name !== '');
  const target = offered.find((element) => nameOf(element) === wanted);
  if (!target) return false;
  const at = { bubbles: true, cancelable: true, composed: true, button: 0 };
  target.focus();
  target.dispatchEvent(new PointerEvent('pointerdown', at));
  target.dispatchEvent(new MouseEvent('mousedown', at));
  target.dispatchEvent(new PointerEvent('pointerup', at));
  target.dispatchEvent(new MouseEvent('mouseup', at));
  target.click();
  return true;
}
