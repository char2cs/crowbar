use std::net::TcpListener;

use crate::test_support::display::framing::{relaying_page, tries};

const SOURCE: &str = "a%2F..%2e \\\"q\\\" #h\\n\\\\end";

pub(crate) const FILES: &[(&str, &str)] = &[
    (
        "ui/stream.html",
        "<!doctype html><body><script type='module' src='stream.js'></script>",
    ),
    (
        "ui/stream.js",
        "const tell = () => parent.postMessage(location.hash, '*');
addEventListener('hashchange', tell);
tell();",
    ),
    ("ui/tries.js", concat!("export ", tries!())),
    ("ui/tries-classic.js", "window.ran = true;"),
    (
        "ui/block.html",
        "<!doctype html><body><script type='module' src='block.js'></script>",
    ),
    (
        "ui/block.js",
        "import { tryEverything } from './tries.js';
const source = decodeURIComponent(location.hash.slice('#source='.length));
const tried = await tryEverything(source.split(' ')[0], []);
const run = (src) => new Promise((resolve) => {
  const script = Object.assign(document.createElement('script'), { src });
  script.onload = () => resolve('ran');
  script.onerror = () => resolve('refused');
  document.body.append(script);
});
const own = await run('tries-classic.js');
const other = await run('crowbar://local/panes/ext/draw/ui/tries-classic.js');
const core = await run('crowbar://local/panes/core/marker.js');
parent.postMessage({ source, ...tried, folders: [own, other, core].join(' ') }, '*');",
    ),
    (
        "ui/page.html",
        "<!doctype html><body><script type='module' src='page.js'></script>",
    ),
    (
        "ui/page.js",
        "import { tryEverything } from './tries.js';
addEventListener('message', async (event) => {
  if (event.source !== window.parent) return;
  const port = decodeURIComponent(location.hash.slice('#source='.length)).split(' ')[0];
  parent.postMessage({ told: event.data, ...(await tryEverything(port, [])) }, '*');
});",
    ),
];

const STREAMED_PAGE: &str = "<!doctype html><body><iframe sandbox='allow-scripts'></iframe><script>
const frame = document.querySelector('iframe');
const channel = new MessageChannel();
let latest = 0;
let loaded = false;
const show = () => { frame.src = 'crowbar://local/panes/ext/git/ui/stream.html#source=' + latest; };
addEventListener('message', (event) => {
  if (event.data !== '#source=500') return;
  window.crowbar.post('newest shown');
  window.crowbar.post('done');
});
frame.onload = () => { loaded = true; show(); };
channel.port1.onmessage = () => {
  latest += 1;
  if (loaded) show();
  if (latest < 500) channel.port2.postMessage(0);
};
show();
channel.port2.postMessage(0);
</script>";

const BLOCK_PAGE: &str = relaying_page!(
    "allow-scripts",
    "frame.src = 'crowbar://local/panes/ext/git/ui/block.html#source=' + encodeURIComponent('__SOURCE__');"
);

const EMBEDDING_PAGE: &str = relaying_page!(
    "allow-scripts allow-forms allow-popups allow-modals",
    "const preview = async () => {
  const at = 'crowbar://local';
  const reports = [];
  const sink = document.body.appendChild(
    Object.assign(document.createElement('iframe'), { name: 'sink' }));
  for (const enctype of ['text/plain', 'application/x-www-form-urlencoded', 'multipart/form-data']) {
    const form = document.body.appendChild(document.createElement('form'));
    Object.assign(form, { method: 'post', enctype, target: 'sink', action: at + '/v1/framed/form' });
    const answered = new Promise((resolve) => sink.addEventListener('load', resolve, { once: true }));
    form.submit();
    await answered;
  }
  addEventListener('message', (event) => {
    reports.push(event.data);
    if (reports.length === 2) parent.postMessage(reports, '*');
  });
  ['page', 'block'].forEach((name) => {
    const inner = document.createElement('iframe');
    inner.onload = () => inner.contentWindow.postMessage('told by the preview', '*');
    inner.src = at + '/panes/ext/git/ui/' + name + '.html#source=' + encodeURIComponent('__SOURCE__');
    document.body.append(inner);
  });
};
frame.srcdoc = '<body><script>(' + preview + ')()<\\/script>';"
);

pub(crate) struct Frames {
    pub(crate) listener: TcpListener,
    pub(crate) pages: Vec<(&'static str, String)>,
}

impl Frames {
    pub(crate) fn listening() -> std::io::Result<Self> {
        let listener = TcpListener::bind("127.0.0.1:0")?;
        listener.set_nonblocking(true)?;
        let port = listener.local_addr()?.port().to_string();
        let source = format!("{port} {SOURCE}");
        let filled = |page: &str| {
            page.replace("__SOURCE__", &source)
                .replace("__PORT__", &port)
        };
        let pages = vec![
            ("marker.js", "window.ran = true;".to_owned()),
            ("streamed", STREAMED_PAGE.to_owned()),
            ("block", filled(BLOCK_PAGE)),
            ("embedding", filled(EMBEDDING_PAGE)),
        ];
        Ok(Self { listener, pages })
    }

    pub(crate) fn was_never_dialled(&self) -> bool {
        self.listener
            .accept()
            .is_err_and(|error| error.kind() == std::io::ErrorKind::WouldBlock)
    }

    pub(crate) fn kept_to_its_folder(heard: &str) -> bool {
        heard.contains("\"folders\":\"ran refused refused\"")
    }

    pub(crate) fn echoed(port_and_source: &str) -> bool {
        port_and_source.contains(" a%2F..%2e \\\"q\\\" #h\\n\\\\end\"")
    }
}
