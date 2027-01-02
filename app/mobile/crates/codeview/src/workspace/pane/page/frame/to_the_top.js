(() => {
  const isScrolled = (element) => element.scrollTop > 0;
  const around = (element) => (element ? [element, ...around(element.parentElement)] : []);
  const middle = document.elementFromPoint(innerWidth / 2, innerHeight / 2);
  const page = around(middle).findLast(isScrolled);
  if (!page) return;
  const key = { key: 'Home', code: 'Home', bubbles: true, cancelable: true };
  if (!page.dispatchEvent(new KeyboardEvent('keydown', key))) return;
  const isStill = matchMedia('(prefers-reduced-motion: reduce)').matches;
  page.scrollTo({ top: 0, behavior: isStill ? 'auto' : 'smooth' });
})();
