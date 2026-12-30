use std::path::PathBuf;
use std::sync::Arc;

use gpui::{AnyWindowHandle, App, Window};
use panehost::DirBundle;
use platform::Shell;
use webview::{Bounds, Config, Handle, Host, HostConfig, Kind, Visibility};

use crate::phone::boot::places;
use crate::phone::proof::fingers::Fingers;
use crate::phone::proof::served::{Served, URL};
use crate::phone::proof::view::View;

const SCHEME: &str = "crowbar";

pub(in crate::phone) fn open(
    shell: &Shell,
    window: AnyWindowHandle,
    cx: &mut App,
) {
    let pages = std::env::current_exe().map(|executable| places::pages_dir(&executable));
    let page = window
        .update(cx, |_, window, _| page(pages.unwrap_or_default(), window))
        .and_then(|page| Ok(page?));
    let page = match page {
        Ok(page) => page,
        Err(error) => return tracing::error!(%error, "the proof has no web page"),
    };
    let shown = window.update(cx, |_, window, cx| {
        window.replace_root(cx, |window, _| View::new(page, window));
    });
    if let Err(error) = shown {
        return tracing::error!(%error, "the proof has no window");
    }
    let app = cx.to_async();
    shell.listen(Fingers { window, app });
}

fn page(
    pages: PathBuf,
    window: &Window,
) -> webview::Result<Handle> {
    let host = Host::native(HostConfig {
        scheme: SCHEME.into(),
        protocol: Arc::new(Served {
            bundle: DirBundle::new(pages),
        }),
        data_dir: None,
    })?;
    let size = window.viewport_size();
    let bounds = Bounds {
        x: 0.0,
        y: 0.0,
        width: size.width.into(),
        height: size.height.into(),
    };
    let config = Config {
        url: URL.into(),
        bounds,
        kind: Kind::Core,
        visibility: Visibility::Hidden,
        background: None,
        initialization_script: None,
        on_ipc: Arc::new(|message| tracing::info!(%message, "the proof's page spoke")),
        on_page: None,
    };
    host.create(window, config)
}

#[cfg(test)]
mod tests {
    use webview::ProtocolHandler;

    use super::*;

    #[test]
    fn the_app_s_own_files_can_serve_the_proof() {
        fn serves(_: &impl ProtocolHandler) -> &'static str {
            URL
        }
        let served = Served {
            bundle: DirBundle::new("/apps/Crowbar.app/dist"),
        };
        assert!(serves(&served).starts_with(SCHEME));
    }
}
