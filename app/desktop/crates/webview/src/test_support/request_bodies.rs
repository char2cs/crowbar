use std::path::PathBuf;
use std::sync::{Arc, mpsc};
use std::time::{Duration, Instant};

use gtk::glib;
use gtk::prelude::{ContainerExt as _, WidgetExt as _};
use webkit2gtk::{FileChooserRequestExt as _, WebViewExt as _};
use wry::{WebView, WebViewBuilder, WebViewBuilderExtUnix as _, WebViewExtUnix as _};

use crate::backend::native::wry_builder::{common_attributes, register_scheme};
use crate::hosted_page::scheme::{
    ProtocolHandler, ProtocolRequest, ProtocolResponder, ProtocolResponse,
};
use crate::hosted_page::view::{Bounds, Config, IpcHandler, Kind, Visibility};

const PAGE: &str = "<!doctype html><meta charset=utf-8><input type=file id=pick><iframe sandbox='allow-scripts'></iframe><script>
const send = async (who, file, tell) => {
  const bytes = new Uint8Array(3 * 1024 * 1024);
  bytes.forEach((_, at) => { bytes[at] = at % 251; });
  const fields = new FormData();
  fields.append('name', 'a');
  const cases = [
    ['empty', ''],
    ['string', 'payload \\u2603'],
    ['bytes', bytes],
    ['params', new URLSearchParams({ a: '1', b: 'x y' })],
    ['fields', fields],
  ];
  if (file) {
    const form = new FormData();
    form.append('name', 'a');
    form.append('file', file);
    form.append('after', 'z');
    cases.push(['file', form]);
  }
  for (const [kind, body] of cases) {
    try {
      const answer = await fetch('crowbar://app/body/' + who + '/' + kind, { method: 'PUT', body });
      tell(who + ' ' + kind + ' ' + answer.status);
    } catch (error) {
      tell(who + ' ' + kind + ' ' + error);
    }
  }
  tell(who + ' done');
};
const post = (text) => window.ipc.postMessage(text);
addEventListener('message', (event) => post(event.data));
pick.onchange = async () => {
  await send('page', pick.files[0], post);
  const frame = document.querySelector('iframe');
  frame.onload = () => frame.contentWindow.postMessage(pick.files[0], '*');
  frame.srcdoc = '<script>addEventListener(\"message\", (event) => (' + send + ')(\"frame\", event.data, (text) => parent.postMessage(text, \"*\")))<\\/script>';
};
addEventListener('load', () => post('ready'));
</script>";
const PATIENCE: Duration = Duration::from_secs(60);
const LARGE: usize = 3 * 1024 * 1024;

fn large() -> Vec<u8> {
    (0..=250_u8).cycle().take(LARGE).collect()
}

fn part(
    boundary: &str,
    (disposition, content): (&str, &[u8]),
) -> Vec<u8> {
    let head = format!("--{boundary}\r\nContent-Disposition: form-data; {disposition}\r\n\r\n");
    [head.as_bytes(), content, b"\r\n"].concat()
}

fn multipart(
    boundary: &str,
    parts: &[(&str, &[u8])],
) -> Vec<u8> {
    let mut body: Vec<u8> = parts
        .iter()
        .flat_map(|sent| part(boundary, *sent))
        .collect();
    body.extend(format!("--{boundary}--\r\n").into_bytes());
    body
}

fn boundary_of(request: &ProtocolRequest) -> Option<&str> {
    request
        .headers
        .iter()
        .find(|(name, _)| name.eq_ignore_ascii_case("content-type"))
        .and_then(|(_, value)| value.split_once("boundary="))
        .map(|(_, boundary)| boundary)
}

fn expected(
    request: &ProtocolRequest,
    file_name: &str,
) -> Option<Vec<u8>> {
    let named: (&str, &[u8]) = ("name=\"name\"", b"a");
    match request.uri.rsplit('/').next()? {
        "empty" => Some(Vec::new()),
        "string" => Some("payload \u{2603}".as_bytes().to_vec()),
        "bytes" => Some(large()),
        "params" => Some(b"a=1&b=x+y".to_vec()),
        "fields" => Some(multipart(boundary_of(request)?, &[named])),
        "file" => {
            let file = format!(
                "name=\"file\"; filename=\"{file_name}\"\r\nContent-Type: application/octet-stream"
            );
            let parts = [named, (&file, &large()), ("name=\"after\"", b"z")];
            Some(multipart(boundary_of(request)?, &parts))
        },
        _ => None,
    }
}

struct Bodies(String);

impl ProtocolHandler for Bodies {
    fn handle(
        &self,
        request: ProtocolRequest,
        respond: ProtocolResponder,
    ) {
        let sent = Some(&request).filter(|request| request.method == "PUT");
        let (status, body) = match sent.and_then(|sent| expected(sent, &self.0)) {
            None => (200, PAGE.as_bytes().to_vec()),
            Some(wanted) if wanted == request.body => (200, Vec::new()),
            Some(_) => (422, Vec::new()),
        };
        respond(ProtocolResponse {
            status,
            headers: vec![
                ("content-type".into(), "text/html".into()),
                ("access-control-allow-origin".into(), "*".into()),
                ("access-control-allow-methods".into(), "PUT".into()),
            ],
            body,
        });
    }
}

struct Picked {
    path: PathBuf,
    name: String,
}

impl Picked {
    fn written() -> std::io::Result<Self> {
        let name = format!("crowbar-body-{}.bin", std::process::id());
        let path = std::env::temp_dir().join(&name);
        std::fs::write(&path, large())?;
        Ok(Self { path, name })
    }
}

impl Drop for Picked {
    fn drop(&mut self) {
        std::fs::remove_file(&self.path).unwrap();
    }
}

fn shown(
    picked: &Picked,
    on_ipc: IpcHandler,
) -> (gtk::Window, WebView) {
    let bounds = Bounds {
        x: 0.0,
        y: 0.0,
        width: 100.0,
        height: 100.0,
    };
    let config = Config {
        url: "crowbar://app/page".into(),
        bounds,
        kind: Kind::Core,
        visibility: Visibility::Shown,
        background: None,
        initialization_script: None,
        on_ipc,
        on_page: None,
    };
    let protocol = Arc::new(Bodies(picked.name.clone()));
    let builder = register_scheme(WebViewBuilder::new(), "crowbar", protocol);
    let host = gtk::Fixed::new();
    let view = common_attributes(builder, "wv-1", &config)
        .build_gtk(&host)
        .unwrap();
    let path = picked.path.to_string_lossy().into_owned();
    view.webview().connect_run_file_chooser(move |_, request| {
        request.select_files(&[&path]);
        true
    });
    let window = gtk::Window::new(gtk::WindowType::Toplevel);
    window.add(&host);
    window.show_all();
    (window, view)
}

fn heard_until(
    messages: &mpsc::Receiver<String>,
    last: &str,
) -> Vec<String> {
    glib::timeout_add_local_once(PATIENCE, || {});
    let deadline = Instant::now() + PATIENCE;
    let mut heard = Vec::new();
    while heard.last().is_none_or(|text| text != last) && Instant::now() < deadline {
        gtk::main_iteration_do(true);
        heard.extend(messages.try_iter());
    }
    heard
}

pub(crate) fn every_kind_of_body_arrives_byte_for_byte() {
    let picked = Picked::written().unwrap();
    let (sender, messages) = mpsc::channel();
    let on_ipc: IpcHandler = Arc::new(move |text| sender.send(text).unwrap());
    let (_window, view) = shown(&picked, on_ipc);
    assert_eq!(heard_until(&messages, "ready"), ["ready"]);
    view.evaluate_script("document.getElementById('pick').click()")
        .unwrap();
    assert_eq!(
        heard_until(&messages, "frame done"),
        [
            "page empty 200",
            "page string 200",
            "page bytes 200",
            "page params 200",
            "page fields 200",
            "page file 200",
            "page done",
            "frame empty 200",
            "frame string 200",
            "frame bytes 200",
            "frame params 200",
            "frame fields 200",
            "frame file 200",
            "frame done",
        ]
    );
}
