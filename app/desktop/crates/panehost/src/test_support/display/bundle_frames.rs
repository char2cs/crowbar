use crate::test_support::display::framing::{relaying_page, tries};
use crate::test_support::display::real_infra::socket_watch::SocketWatch;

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

const STREAMED_PAGE: &str = include_str!("pages/streamed.html");

const BLOCK_PAGE: &str = relaying_page!(
    "allow-scripts",
    "frame.src = 'crowbar://local/panes/ext/git/ui/block.html#source=' + encodeURIComponent('__SOURCE__');"
);

const EMBEDDING_PAGE: &str = relaying_page!(
    "allow-scripts allow-forms allow-popups allow-modals",
    include_str!("pages/embedding.js")
);

pub(crate) struct Frames {
    watch: SocketWatch,
    pub(crate) pages: Vec<(&'static str, String)>,
}

impl Frames {
    pub(crate) fn listening() -> std::io::Result<Self> {
        let watch = SocketWatch::listening()?;
        let port = watch.port()?.to_string();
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
        Ok(Self { watch, pages })
    }

    pub(crate) fn was_never_dialled(&self) -> bool {
        self.watch.was_never_dialled()
    }

    pub(crate) fn kept_to_its_folder(heard: &str) -> bool {
        heard.contains("\"folders\":\"ran refused refused\"")
    }

    pub(crate) fn echoed(port_and_source: &str) -> bool {
        port_and_source.contains(" a%2F..%2e \\\"q\\\" #h\\n\\\\end\"")
    }
}
