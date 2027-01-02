(() => {
  const LASTS = 450;
  const isScrolled = (element) => element.scrollTop > 0;
  const around = (element) => (element ? [element, ...around(element.parentElement)] : []);
  const middle = document.elementFromPoint(innerWidth / 2, innerHeight / 2);
  const page = around(middle).findLast(isScrolled);
  if (!page) return;
  const key = { key: 'Home', code: 'Home', bubbles: true, cancelable: true };
  if (!page.dispatchEvent(new KeyboardEvent('keydown', key))) return;
  const isStill = matchMedia('(prefers-reduced-motion: reduce)').matches;
  const began = performance.now() - (isStill ? LASTS : 0);
  const finger = new AbortController();
  const ahead = (now) => (1 - Math.min(Math.max(now - began, 0) / LASTS, 1)) ** 3;
  const rise = (before) => (now) => {
    if (finger.signal.aborted) return;
    const hasArrived = before === 0 && page.scrollTop === 0;
    if (hasArrived) return finger.abort();
    const left = ahead(now);
    page.scrollTop *= left && left / before;
    if (left === 0) page.dispatchEvent(new Event('scroll'));
    requestAnimationFrame(rise(left));
  };
  const held = { capture: true, passive: true, signal: finger.signal };
  addEventListener('touchstart', () => finger.abort(), held);
  requestAnimationFrame(rise(1));
})();
