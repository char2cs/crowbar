(() => {
  const queue = [];
  let bindings = [];
  let generation = new URLSearchParams(window.location.search).get('g') || '0';
  const { token } = window.__CROWBAR__;
  delete window.__CROWBAR__.token;
  try {
    const lookup = new XMLHttpRequest();
    lookup.open('GET', window.__CROWBAR__.api + '/__crowbar/relay', false);
    lookup.send();
    if (lookup.status === 200) window.__CROWBAR__.ws = JSON.parse(lookup.responseText);
  } catch (error) {
    console.error('crowbar: relay lookup failed', error);
  }
  const crowbar = {
    post: (text) => window.ipc.postMessage(token + '.' + generation + ':' + text),
    onmessage: null,
  };
  const mac = navigator.platform.toLowerCase().includes('mac');
  const unnamed = (event) => (mac ? event.ctrlKey : event.metaKey);
  const held = (event) => {
    const parts = [];
    if (mac ? event.metaKey : event.ctrlKey) parts.push('mod');
    if (event.shiftKey) parts.push('shift');
    if (event.altKey) parts.push('alt');
    return parts;
  };
  const chord = (event) => {
    const digit = /^Digit([0-9])$/.exec(event.code);
    const letter = !/^[ -~]$/.test(event.key) && /^Key([A-Z])$/.exec(event.code);
    const named = digit || letter;
    return [...held(event), (named ? named[1] : event.key).toLowerCase()].join('+');
  };
  const asTyped = (event) => {
    const { key } = event;
    const symbol = key.length === 1 && key !== ' ' && key.toLowerCase() === key.toUpperCase();
    if (!event.shiftKey || !symbol) return '';
    return [...held(event).filter((part) => part !== 'shift'), key].join('+');
  };
  const bound = (pressed) => bindings.find((binding) => binding.keys === pressed);
  const forward = (event) => {
    if (event.defaultPrevented || unnamed(event)) return;
    const hit = bound(asTyped(event)) || bound(chord(event));
    if (!hit) return;
    event.preventDefault();
    crowbar.post(JSON.stringify({ sdk: 1, kind: 'command.run', command: hit.command }));
  };
  window.addEventListener(
    'keydown',
    () => {
      window.removeEventListener('keydown', forward);
      window.addEventListener('keydown', forward);
    },
    true,
  );
  let hovered = false;
  const hover = (value) => {
    if (hovered === value) return;
    hovered = value;
    crowbar.post(JSON.stringify({ sdk: 1, kind: 'shell.hover', hovered: value }));
  };
  document.documentElement.addEventListener('mouseenter', () => hover(true));
  document.documentElement.addEventListener('mouseleave', () => hover(false));
  window.addEventListener(
    'pointerdown',
    () => crowbar.post(JSON.stringify({ sdk: 1, kind: 'shell.focus' })),
    true,
  );
  window.__crowbarReaddress = (next) => {
    generation = String(next);
    const address = new URL(window.location.href);
    address.searchParams.set('g', generation);
    window.history.replaceState(window.history.state, '', address);
  };
  window.__crowbarReceive = (text) => {
    try {
      const frame = JSON.parse(text);
      if (frame.kind === 'keybindings') bindings = frame.bindings;
    } catch (error) {
      console.error('crowbar: unreadable frame', error);
    }
    if (crowbar.onmessage) crowbar.onmessage(text);
    else queue.push(text);
  };
  Object.defineProperty(crowbar, 'onmessage', {
    get: () => crowbar._handler || null,
    set: (handler) => {
      crowbar._handler = handler;
      while (handler && queue.length) handler(queue.shift());
    },
  });
  window.crowbar = crowbar;
})();
