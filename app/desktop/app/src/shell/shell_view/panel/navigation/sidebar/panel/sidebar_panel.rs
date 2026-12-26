use gpui::{App, Entity};
use panehost::{SidebarPanel, VisiblePane};
use sidebarview::{PanelHole, Sidebar};

use crate::shell::shell_view::ShellView;

use crate::shell::window::frame::pixels::to_bounds;

fn hosted(
    hole: PanelHole,
    window: Option<u64>,
) -> Option<VisiblePane> {
    let PanelHole {
        panel,
        entry,
        context,
        bounds,
    } = hole;
    let slot = SidebarPanel {
        extension: panel.extension,
        panel: panel.panel,
        entry,
        thread_id: context.thread_id,
        folder_id: context.folder_id,
        window,
    };
    VisiblePane::sidebar(slot, to_bounds(bounds), webview::Corners::default()).ok()
}

impl ShellView {
    pub(crate) fn sidebar_panel_pane(
        &self,
        cx: &App,
    ) -> Option<VisiblePane> {
        panel_pane(&self.sidebar, None, cx)
    }
}

pub(crate) fn panel_pane(
    sidebar: &Entity<Sidebar>,
    window: Option<u64>,
    cx: &App,
) -> Option<VisiblePane> {
    hosted(sidebar.read(cx).panel_hole()?, window)
}

#[cfg(test)]
mod tests {
    use gpui::{Bounds, point, px, size};
    use sidebar::{ExtensionPanel, PanelContext};

    use super::*;

    fn hole() -> PanelHole {
        let context = PanelContext {
            thread_id: Some("t1".into()),
            folder_id: Some("f1".into()),
        };
        let at = point(px(4.0), px(8.0));
        PanelHole {
            panel: ExtensionPanel::new("git", "changes"),
            entry: "ui/changes.html".into(),
            context,
            bounds: Bounds::new(at, size(px(200.0), px(300.0))),
        }
    }

    #[test]
    fn a_hole_becomes_a_pane_slot_with_the_panel_the_entry_and_the_context() {
        let popped = hosted(hole(), Some(7)).unwrap();
        assert_eq!(
            popped.pane.as_str(),
            "sidebar:git.changes:7",
            "its window's"
        );
        let shown = hosted(hole(), None).unwrap();
        assert_eq!(shown.pane.as_str(), "sidebar:git.changes");
        assert_eq!((shown.bounds.x, shown.bounds.width), (4.0, 200.0));
        let panel = shown.panel.unwrap();
        assert_eq!(
            (panel.entry.as_str(), panel.thread_id.as_deref()),
            ("ui/changes.html", Some("t1"))
        );
    }
}
