mod panel_bounds;
mod panel_hole;
mod panel_icon;
mod panel_watch;

pub(crate) use panel_bounds::PanelBounds;
pub use panel_hole::PanelHole;
pub(crate) use panel_icon::panel_icons;
use panel_watch::PanelWatch;

use gpui::{
    AnyElement, Context, InteractiveElement, IntoElement, ParentElement, Styled, canvas, div,
};
use sidebar::{ExtensionPanel, Mode, Visibility};

use crate::sidebar::{Event, Sidebar};

impl Sidebar {
    pub(crate) fn extension_panel(
        &mut self,
        panel: &ExtensionPanel,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let watch = PanelWatch::new(self.panel_bounds.clone(), cx.entity());
        let hole = canvas(
            move |area, window, cx| watch.place(area, window, cx),
            |_, (), _, _| {},
        )
        .size_full();
        div()
            .size_full()
            .debug_selector(|| format!("extension-panel-{}-{}", panel.extension, panel.panel))
            .child(hole)
            .into_any_element()
    }

    pub(crate) fn withdraw_panel(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.panel_bounds.clear() {
            cx.emit(Event::PanelPlaced);
        }
    }

    pub fn choose_first_panel(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let panels = self.data.extension_panels();
        let Some(first) = panels.into_iter().next() else {
            return;
        };
        self.choose_mode(Mode::Extension(first.panel), cx);
    }

    pub fn panel_hole(&self) -> Option<PanelHole> {
        let Mode::Extension(panel) = self.shown_mode() else {
            return None;
        };
        let closed = self.panel.visibility() == Visibility::Closed;
        if closed && !self.peek.is_wanted() {
            return None;
        }
        let bounds = self.panel_bounds.last()?;
        let listed = self.data.extension_panels();
        let entry = listed.into_iter().find(|listed| listed.panel == panel)?;
        Some(PanelHole {
            panel,
            entry: entry.entry,
            context: self.data.panel_context(),
            bounds,
        })
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Bounds, size};
    use sidebar::{PanelContext, PanelEntry};

    use super::*;
    use crate::test_support::prelude::*;

    fn data() -> DemoShell {
        let panel = ExtensionPanel::new("git", "changes");
        DemoShell::reference()
            .with_panels(vec![PanelEntry::new(
                panel,
                "Changes",
                "git-branch",
                "ui/changes.html",
            )])
            .with_panel_context(PanelContext {
                thread_id: Some("t1".into()),
                folder_id: Some("f1".into()),
            })
    }

    fn changes() -> Mode {
        Mode::Extension(ExtensionPanel::new("git", "changes"))
    }

    #[gpui::test]
    fn the_bar_lists_the_panel_and_choosing_it_opens_its_slot_with_the_context(
        cx: &mut TestAppContext
    ) {
        let (_, sidebar, cx) = open(cx, data());
        assert_eq!(sidebar.read_with(cx, |this, _| this.panel_hole()), None);
        sidebar.update(cx, |this, cx| this.set_mode(changes(), cx));
        cx.run_until_parked();
        let hole = sidebar
            .read_with(cx, |this, _| this.panel_hole())
            .expect("the slot");
        assert_eq!(hole.panel, ExtensionPanel::new("git", "changes"));
        assert_eq!(hole.entry, "ui/changes.html");
        assert_eq!(hole.context.thread_id.as_deref(), Some("t1"));
        assert_eq!(hole.context.folder_id.as_deref(), Some("f1"));
        assert!(hole.bounds.size.width > px(0.0) && hole.bounds.size.height > px(0.0));
    }

    #[gpui::test]
    fn the_shortcut_opens_the_first_panel_and_does_nothing_without_one(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, data());
        sidebar.update(cx, Sidebar::choose_first_panel);
        assert_eq!(
            sidebar.read_with(cx, |this, _| this.shown_mode()),
            changes()
        );
        let (_, bare, cx) = open(cx, DemoShell::reference());
        bare.update(cx, Sidebar::choose_first_panel);
        assert_eq!(bare.read_with(cx, |this, _| this.shown_mode()), Mode::Chats);
    }

    #[gpui::test]
    fn a_hidden_sidebar_has_no_slot_until_it_is_painted_again(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, data());
        sidebar.update(cx, |this, cx| this.set_mode(changes(), cx));
        cx.run_until_parked();
        sidebar.update_in(cx, Sidebar::toggle);
        cx.run_until_parked();
        assert_eq!(sidebar.read_with(cx, |this, _| this.panel_hole()), None);
        sidebar.update_in(cx, Sidebar::toggle);
        cx.run_until_parked();
        assert!(sidebar.read_with(cx, |this, _| this.panel_hole()).is_some());
    }

    #[gpui::test]
    fn a_card_sliding_out_of_a_hidden_sidebar_leaves_no_slot(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, data());
        sidebar.update(cx, |this, cx| this.set_mode(changes(), cx));
        cx.run_until_parked();
        sidebar.update_in(cx, Sidebar::toggle);
        cx.run_until_parked();
        let last = Bounds::new(point(px(-90.0), px(0.0)), size(px(90.0), px(90.0)));
        sidebar.update(cx, |this, _| this.panel_bounds.place(last));
        assert_eq!(sidebar.read_with(cx, |this, _| this.panel_hole()), None);
    }

    #[gpui::test]
    fn without_the_extension_the_choice_falls_back_to_chats_and_no_slot_shows(
        cx: &mut TestAppContext
    ) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update(cx, |this, cx| this.set_mode(changes(), cx));
        cx.run_until_parked();
        assert_eq!(sidebar.read_with(cx, |this, _| this.panel_hole()), None);
        assert_eq!(
            sidebar.read_with(cx, |this, _| this.shown_mode()),
            Mode::Chats
        );
    }
}
