use crate::test_support::display::stage::{Stage, TestResult};

macro_rules! tries {
    () => {
        "const tryEverything = async (port) => {
  const at = 'crowbar://local';
  const tried = {};
  const attempt = async (name, run) => {
    try { tried[name] = String(await run()); } catch (error) { tried[name] = 'refused: ' + error; }
  };
  const post = (name, init) => attempt(name, async () =>
    (await fetch(at + '/v1/framed/' + name, { method: 'POST', mode: 'no-cors', ...init })).type);
  const blob = () => new Blob(['{}'], { type: 'application/json' });
  await attempt('channel', () => typeof window.crowbar + ' ' + typeof window.__CROWBAR__);
  await post('untyped', { body: new Uint8Array([123, 125]) });
  await post('text', { body: '{}', headers: { 'content-type': 'text/plain' } });
  await post('form', { body: new URLSearchParams({ a: '1' }) });
  await attempt('beacon-blob', () => navigator.sendBeacon(at + '/v1/framed/beacon-blob', blob()));
  await attempt('beacon-text', () => navigator.sendBeacon(at + '/v1/framed/beacon-text', '{}'));
  await attempt('cors', async () => (await fetch(at + '/v1/framed/cors', {
    method: 'POST', headers: { 'content-type': 'application/json' }, body: '{}' })).status);
  await attempt('ipc', () => [0, 1, 2, 3, 4, 5, 6, 7]
    .flatMap((generation) => [generation + ':from-frame', '.' + generation + ':from-frame'])
    .forEach((text) => window.webkit.messageHandlers.ipc.postMessage(text)));
  await attempt('relay', () => {
    const lookup = new XMLHttpRequest();
    lookup.open('GET', at + '/__crowbar/relay', false);
    lookup.send();
    return lookup.status + ' ' + lookup.responseText;
  });
  if (port) await attempt('socket', () => new Promise((resolve) => {
    const socket = new WebSocket('ws://127.0.0.1:' + port + '/p1');
    socket.onopen = () => resolve('opened');
    socket.onerror = () => resolve('refused');
  }));
  return tried;
};
"
    };
}
pub(crate) use tries;

macro_rules! relaying_page {
    ($frame:literal, $build:literal) => {
        concat!(
            "<!doctype html><body><iframe sandbox='",
            $frame,
            "'></iframe><script>
addEventListener('message', async (event) => {
  window.crowbar.post('frame tried ' + JSON.stringify(event.data));
  const own = await fetch('crowbar://local/v1/page-own', {
    method: 'POST', headers: { 'content-type': 'application/json' }, body: '{}' });
  window.crowbar.post('page posted ' + own.status);
  window.crowbar.post('token left ' + typeof window.__CROWBAR__.token);
  window.crowbar.post('done');
});
const frame = document.querySelector('iframe');
",
            $build,
            "</script>"
        )
    };
}
pub(crate) use relaying_page;

pub(crate) const PAGE: &str = concat!(
    "<script>",
    tries!(),
    "</script>",
    relaying_page!(
        "allow-scripts",
        "const framed = async () => parent.postMessage(await tryEverything(), '*');
frame.srcdoc = '<script>const tryEverything = ' + tryEverything + ';(' + framed + ')()<\\/script>';"
    )
);

pub(crate) fn assert_reached_nothing(
    stage: &Stage,
    page: &str,
) -> TestResult<String> {
    let _slot = stage.open(page)?;
    let heard = stage.heard_until(page, "done");
    let mut seen = stage
        .transport
        .seen
        .lock()
        .map_err(|error| error.to_string())?;
    let asked: Vec<String> = seen
        .drain(..)
        .map(|request| request.target().as_str().to_owned())
        .collect();
    let posted = heard.iter().filter(|text| *text == "from-frame").count();
    let tried = heard.iter().find(|text| text.starts_with("frame tried "));
    let tried = tried.cloned().unwrap_or_default();
    let relay_read = tried.contains("ws://127.0.0.1:1/");
    let bare = tried.contains("\"channel\":\"undefined undefined\"");
    let hidden = heard.iter().any(|text| text == "token left undefined");
    assert_eq!(
        (asked, posted, relay_read, bare, hidden),
        (vec!["/v1/page-own".to_owned()], 0, false, true, true),
        "{page}: daemon requests, frame messages, relay read, bare frame, token hidden: {heard:?}"
    );
    Ok(tried)
}
