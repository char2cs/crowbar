use gpui::{
    AnyElement, App, Context, Entity, InteractiveElement, IntoElement, ParentElement, Styled,
    Window, div,
};
use sidebar::{Focus, Mode, PanelEntry, Scope};
use ui::{IconName, Surface, TabItem, Tabs};

use crate::column::mark::LabelVisibility;
use crate::panels::panel_icons;
use crate::sidebar::Sidebar;
use crate::sidebar::{SPACE_MD, SPACE_SM};

type Current<'a> = (&'a Mode, (Scope, Focus), &'a [PanelEntry]);

fn look(
    mode: &Mode,
    panels: &[PanelEntry],
) -> (IconName, IconName, String) {
    match mode {
        Mode::Chats => (
            IconName::ChatsCircle,
            IconName::ChatsCircleFill,
            "Chats".into(),
        ),
        Mode::Files => (
            IconName::FolderOpen,
            IconName::FolderOpenFill,
            "Files".into(),
        ),
        Mode::Extension(panel) => {
            let entry = panels.iter().find(|entry| &entry.panel == panel);
            let (plain, filled) = panel_icons(entry.map_or("", |entry| entry.icon.as_str()));
            let title = entry.map_or_else(String::new, |entry| entry.title.clone());
            (plain, filled, title)
        },
    }
}

fn item(
    mode: &Mode,
    labels: LabelVisibility,
    current: Current<'_>,
) -> TabItem {
    let (shown, offered, panels) = current;
    let (icon, selected, label) = look(mode, panels);
    let tab = match (labels, mode == shown) {
        (LabelVisibility::All, _) | (LabelVisibility::ActiveOnly, true) => {
            TabItem::icon(icon, selected).with_label(label)
        },
        (LabelVisibility::ActiveOnly | LabelVisibility::Hidden, _) => TabItem::icon(icon, selected),
    };
    let (scope, focus) = offered;
    if scope.is_available(mode, (focus, panels)) {
        return tab;
    }
    tab.disabled()
}

fn selector(
    sidebar: Entity<Sidebar>,
    listed: Vec<Mode>,
) -> impl Fn(usize, &mut Window, &mut App) + 'static {
    move |index, window, cx| select(&sidebar, listed.get(index).cloned(), window, cx)
}

fn select(
    sidebar: &Entity<Sidebar>,
    mode: Option<Mode>,
    window: &mut Window,
    cx: &mut App,
) {
    let Some(mode) = mode else {
        return;
    };
    sidebar.update(cx, |this, cx| {
        release_tree(this, window, cx);
        this.set_mode(mode, cx);
    });
}

fn release_tree(
    sidebar: &Sidebar,
    window: &mut Window,
    cx: &mut App,
) {
    if sidebar.files_focus.contains_focused(window, cx) {
        window.blur(cx);
    }
}

impl Sidebar {
    pub(crate) fn mode_bar(
        &mut self,
        width: f32,
        cx: &mut Context<'_, Self>,
    ) -> AnyElement {
        let (focus, scope) = (self.data.focus(), self.scope);
        let panels = self.data.extension_panels();
        let shown = self.shown_mode();
        let labels = LabelVisibility::for_sidebar(width);
        let listed = scope.listed(&panels);
        let selected = listed.iter().position(|mode| *mode == shown).unwrap_or(0);
        let current = (&shown, (scope, focus), panels.as_slice());
        let items = listed
            .iter()
            .map(|mode| item(mode, labels, current))
            .collect();
        let sidebar = cx.entity();
        let tabs = Tabs::new("sidebar-modes", items, selected)
            .on(Surface::Chrome)
            .on_select(selector(sidebar, listed));
        let track = div()
            .flex_1()
            .min_w_0()
            .debug_selector(|| "mode-track".into())
            .child(tabs);
        div()
            .debug_selector(|| "mode-bar".into())
            .flex()
            .flex_none()
            .items_center()
            .px(SPACE_MD)
            .py(SPACE_SM)
            .child(track)
            .into_any_element()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::prelude::*;

    use sidebar::Focus;

    #[gpui::test]
    fn choosing_a_panel_the_extension_lists_shows_it(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, with_changes_panel(DemoShell::reference()));
        sidebar.update(cx, |this, cx| this.set_mode(changes_mode(), cx));
        cx.run_until_parked();
        let shown = sidebar.read_with(cx, |this, _| this.shown_mode());
        assert_eq!(shown, changes_mode());
    }

    #[gpui::test]
    fn the_panel_is_one_tab_after_files(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, with_changes_panel(DemoShell::reference()));
        let listed = sidebar.read_with(cx, |this, _| {
            this.scope.listed(&this.data.extension_panels())
        });
        assert_eq!(listed, [Mode::Chats, Mode::Files, changes_mode()]);
    }

    #[gpui::test]
    fn a_panel_whose_extension_is_off_is_not_chosen(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update(cx, |this, cx| this.set_mode(changes_mode(), cx));
        let shown = sidebar.read_with(cx, |this, _| this.shown_mode());
        assert_eq!(shown, Mode::Chats);
    }

    #[gpui::test]
    fn a_mode_the_focus_cannot_use_is_refused(cx: &mut TestAppContext) {
        let data = DemoShell::reference().with_focus(Focus::Nothing);
        let (_, sidebar, cx) = open(cx, data);
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        assert_eq!(
            sidebar.read_with(cx, |this, _| this.mode.clone()),
            Mode::Chats
        );
    }

    #[gpui::test]
    fn switching_views_takes_focus_from_the_files_tree_and_with_it_the_rows_highlight(
        cx: &mut TestAppContext
    ) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        cx.run_until_parked();
        sidebar.update_in(cx, |this, window, cx| {
            let first = this.visible_files()[0].path.clone();
            this.apply(Intent::SelectFile(first), window, cx);
        });
        cx.run_until_parked();
        let lit = |cx: &mut gpui::VisualTestContext| cx.debug_bounds("file-selected").is_some();
        assert!(
            lit(cx),
            "a clicked row is highlighted while the tree has focus"
        );
        for mode in [Mode::Chats, Mode::Files] {
            cx.update(|window, cx| select(&sidebar, Some(mode.clone()), window, cx));
            cx.run_until_parked();
        }
        assert!(
            !lit(cx),
            "develop drops the highlight once the tree loses focus"
        );
    }

    #[gpui::test]
    fn a_chat_sidebar_offers_files_and_changes_alone(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open_chat(cx, with_changes_panel(DemoShell::reference()));
        sidebar.update_in(cx, |this, window, cx| {
            this.toggle(window, cx);
            this.set_mode(changes_mode(), cx);
        });
        cx.run_until_parked();
        let track = cx.debug_bounds("mode-track").expect("the track");
        let first = point(track.left() + track.size.width / 4.0, track.center().y);
        cx.simulate_click(first, gpui::Modifiers::none());
        cx.run_until_parked();
        assert_eq!(
            sidebar.read_with(cx, |this, _| this.mode.clone()),
            Mode::Files
        );
    }

    #[gpui::test]
    fn the_mode_track_is_34px_with_6_by_8_margins(cx: &mut TestAppContext) {
        let (_, _, cx) = open(cx, DemoShell::reference());
        let bar = cx.debug_bounds("mode-bar").expect("the bar");
        let track = cx.debug_bounds("mode-track").expect("the track");
        assert_eq!(f32::from(track.size.height), 34.0);
        let margins = (track.top() - bar.top(), bar.bottom() - track.bottom());
        assert_eq!(margins, (px(6.0), px(6.0)));
        let sides = (track.left() - bar.left(), bar.right() - track.right());
        assert_eq!(sides, (px(8.0), px(8.0)));
    }

    #[test]
    fn the_active_tab_alone_keeps_its_label_in_a_narrow_column() {
        let shown = (
            &Mode::Files,
            (Scope::Window, Focus::Workspace),
            [].as_slice(),
        );
        let active = item(&Mode::Files, LabelVisibility::ActiveOnly, shown);
        let idle = item(&Mode::Chats, LabelVisibility::ActiveOnly, shown);
        assert_ne!(format!("{active:?}"), format!("{idle:?}"));
    }
}
