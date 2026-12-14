use std::cell::RefCell;

use gpui::{Bounds, Pixels};
use panehost::{SidebarPanel, VisiblePane};
use settingsview::WebviewHost;

use crate::panes::content::settings_panes::is_settings;
use crate::shell::inbox::shell_request::ShellRequest;
use crate::shell::shell_view::ShellView;
use crate::shell::window::pixels::to_bounds;

const PANEL: &str = "settings";

struct Slot {
    extension: String,
    entry: String,
    bounds: Option<Bounds<Pixels>>,
}

pub(crate) struct SettingsWebviews {
    slot: RefCell<Option<Slot>>,
    requests: async_channel::Sender<ShellRequest>,
}

impl SettingsWebviews {
    pub(crate) fn new(requests: async_channel::Sender<ShellRequest>) -> Self {
        Self {
            slot: RefCell::default(),
            requests,
        }
    }

    pub(crate) fn visible(&self) -> Option<VisiblePane> {
        let held = self.slot.borrow();
        let slot = held.as_ref()?;
        let panel = SidebarPanel {
            extension: slot.extension.clone(),
            panel: PANEL.to_owned(),
            entry: slot.entry.clone(),
            thread_id: None,
            folder_id: None,
        };
        VisiblePane::sidebar(panel, to_bounds(slot.bounds?), webview::Corners::default()).ok()
    }

    fn moved(&self) {
        if self
            .requests
            .try_send(ShellRequest::SettingsWebviewMoved)
            .is_err()
        {
            tracing::debug!("the shell is closing; a settings webview move goes unseen");
        }
    }
}

impl WebviewHost for SettingsWebviews {
    fn open(
        &self,
        extension: &str,
        entry: &str,
    ) {
        *self.slot.borrow_mut() = Some(Slot {
            extension: extension.to_owned(),
            entry: entry.to_owned(),
            bounds: None,
        });
        self.moved();
    }

    fn place(
        &self,
        extension: &str,
        bounds: Bounds<Pixels>,
    ) {
        let changed = self
            .slot
            .borrow_mut()
            .as_mut()
            .filter(|slot| slot.extension == extension)
            .is_some_and(|slot| slot.bounds.replace(bounds) != Some(bounds));
        if changed {
            self.moved();
        }
    }

    fn close(
        &self,
        extension: &str,
    ) {
        let closed = self
            .slot
            .borrow_mut()
            .take_if(|slot| slot.extension == extension)
            .is_some();
        if closed {
            self.moved();
        }
    }
}

impl ShellView {
    pub(crate) fn settings_webview_pane(&self) -> Option<VisiblePane> {
        let layout = self.state.layout();
        let tab = layout.showing(&self.state.space())?;
        let showing_settings = tab.pane_ids().iter().any(|pane| is_settings(layout, pane));
        showing_settings.then(|| self.settings_webviews.visible())?
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px, size};

    use super::*;

    fn area() -> Bounds<Pixels> {
        Bounds::new(point(px(10.0), px(20.0)), size(px(300.0), px(240.0)))
    }

    #[test]
    fn a_page_opens_places_and_closes_one_pane_slot_and_each_change_wakes_the_shell() {
        let (requests, queue) = async_channel::unbounded();
        let host = SettingsWebviews::new(requests);
        host.open("dw", "ui/index.html#settings");
        assert!(host.visible().is_none());
        host.place("dw", area());
        host.place("dw", area());
        let shown = host.visible().unwrap();
        assert_eq!(shown.pane.as_str(), "sidebar:dw.settings");
        let panel = shown.panel.unwrap();
        assert_eq!(panel.entry, "ui/index.html#settings");
        assert_eq!((shown.bounds.x, shown.bounds.width), (10.0, 300.0));
        host.close("other");
        assert!(host.visible().is_some());
        host.close("dw");
        assert!(host.visible().is_none());
        let woken: Vec<ShellRequest> = std::iter::from_fn(|| queue.try_recv().ok()).collect();
        assert_eq!(woken, vec![ShellRequest::SettingsWebviewMoved; 3]);
    }
}
