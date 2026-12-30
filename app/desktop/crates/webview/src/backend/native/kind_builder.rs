use std::sync::Arc;

use protocol::{ExtensionId, HostId};
use raw_window_handle::HasWindowHandle;
use wry::{WebView, WebViewBuilder, WebViewBuilderExtDarwin as _};

use crate::backend::native::wry_builder::register_scheme;
use crate::error::{Error, Result};
use crate::hosted_page::scheme::ProtocolHandler;
use crate::hosted_page::view::{Config, Kind};

const STORE_ID_BYTES: usize = 16;
const BROWSER_STORE: [u8; STORE_ID_BYTES] = *b"crowbar.browser!";

fn store_identifier(
    (host, extension): (&HostId, &ExtensionId),
    install: &str,
) -> [u8; STORE_ID_BYTES] {
    const OFFSET_BASIS: u128 = 0x6c62_2727_e07b_b014_62b8_2175_6295_c58d;
    const PRIME: u128 = 0x0000_0000_0100_0000_0000_0000_0000_013b;
    let owner = [host.as_str(), "\0", extension.as_str(), "\0", install].concat();
    let hash = owner.bytes().fold(OFFSET_BASIS, |hash, byte| {
        (hash ^ u128::from(byte)).wrapping_mul(PRIME)
    });
    hash.to_be_bytes()
}

pub(crate) fn scratch_browser_view(parent: Option<impl HasWindowHandle>) -> Result<WebView> {
    let parent = parent.ok_or(Error::UnsupportedParent("no window hosts a web view yet"))?;
    Ok(WebViewBuilder::new()
        .with_data_store_identifier(BROWSER_STORE)
        .build_as_child(&parent)?)
}

const fn see_through(kind: &Kind) -> bool {
    !matches!(kind, Kind::Browser)
}

pub(crate) fn builder_for<'a>(
    (scheme, protocol): (&str, &Arc<dyn ProtocolHandler>),
    config: &Config,
) -> WebViewBuilder<'a> {
    let scheme = |builder| register_scheme(builder, scheme, Arc::clone(protocol));
    let builder = match &config.kind {
        Kind::Core => scheme(WebViewBuilder::new()),
        Kind::Extension {
            host,
            extension,
            install,
            ..
        } => scheme(WebViewBuilder::new())
            .with_data_store_identifier(store_identifier((host, extension), install)),
        Kind::Browser => WebViewBuilder::new().with_data_store_identifier(BROWSER_STORE),
    };
    let builder = builder.with_transparent(see_through(&config.kind));
    match config.background {
        Some(color) => builder.with_background_color(color.rgba()),
        None => builder,
    }
}

#[cfg(test)]
mod tests {
    use raw_window_handle::{HandleError, WindowHandle};

    use super::*;

    struct NoWindow;

    impl HasWindowHandle for NoWindow {
        fn window_handle(&self) -> std::result::Result<WindowHandle<'_>, HandleError> {
            Err(HandleError::Unavailable)
        }
    }

    #[test]
    fn the_shell_s_own_pages_are_see_through_and_a_browser_page_is_not() {
        let cases = [
            (Kind::Core, true, "pane pages sit on the pane box"),
            (Kind::Browser, false, "a site expects its own ground"),
        ];
        for (kind, want, why) in cases {
            assert_eq!(see_through(&kind), want, "{why}");
        }
    }

    #[test]
    fn stores_are_stable_and_differ_by_host_extension_and_install() {
        let local = HostId::new("local").unwrap();
        let box_host = HostId::new("build-box").unwrap();
        let git = ExtensionId::new("git").unwrap();
        let draw = ExtensionId::new("draw").unwrap();
        let base = store_identifier((&local, &git), "i1");
        assert_eq!(base, store_identifier((&local, &git), "i1"), "stable");
        let others = [
            ("extension", store_identifier((&local, &draw), "i1")),
            ("host", store_identifier((&box_host, &git), "i1")),
            ("install", store_identifier((&local, &git), "i2")),
        ];
        for (name, other) in others {
            assert_ne!(base, other, "{name}");
        }
    }

    #[test]
    fn a_scratch_view_needs_a_live_window_to_sit_in() {
        let result = scratch_browser_view(None::<NoWindow>);
        assert!(
            matches!(result, Err(Error::UnsupportedParent(_))),
            "no window"
        );
    }
}
