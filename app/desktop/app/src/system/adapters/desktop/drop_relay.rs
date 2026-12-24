use std::collections::HashMap;

use gpui::{App, Global, Window, WindowId};
use platform::XdndProxy;

#[derive(Default)]
struct DropRelay {
    proxies: HashMap<WindowId, XdndProxy>,
}

impl Global for DropRelay {}

pub(crate) fn install(
    window: &Window,
    cx: &mut App,
) {
    if let Err(error) = start(window, cx) {
        tracing::warn!(%error, "drags cannot reach the web views");
    }
}

fn start(
    window: &Window,
    cx: &mut App,
) -> anyhow::Result<()> {
    let webview::ParentWindow::X11(xid) = webview::ParentWindow::from_window(window)? else {
        return Ok(());
    };
    let proxy = XdndProxy::install(xid)?;
    let id = window.window_handle().window_id();
    relays(cx).proxies.insert(id, proxy);
    Ok(())
}

fn relays(cx: &mut App) -> &mut DropRelay {
    if !cx.has_global::<DropRelay>() {
        cx.set_global(DropRelay::default());
        cx.on_window_closed(forget).detach();
    }
    cx.global_mut::<DropRelay>()
}

fn forget(
    cx: &mut App,
    closed: WindowId,
) {
    cx.global_mut::<DropRelay>().proxies.remove(&closed);
}

#[cfg(test)]
mod tests {
    use gpui::{Empty, TestAppContext};

    use super::*;

    #[gpui::test]
    fn a_window_without_an_x11_handle_gets_no_relay(cx: &mut TestAppContext) {
        let window = cx.add_window(|_, _| Empty);
        let relayed = window
            .update(cx, |_, window, cx| {
                install(window, cx);
                cx.has_global::<DropRelay>()
            })
            .unwrap_or_default();
        assert!(!relayed);
    }
}
