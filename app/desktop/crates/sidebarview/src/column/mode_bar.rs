use gpui::{
    AnyElement, App, Context, Entity, InteractiveElement, IntoElement, ParentElement, Styled,
    Window, div,
};
use sidebar::{Focus, Mode, Scope};
use ui::{IconName, Surface, TabItem, Tabs};

use crate::column::label_visibility::LabelVisibility;
use crate::sidebar::Sidebar;
use crate::sidebar::{SPACE_MD, SPACE_SM};

fn item(
    mode: Mode,
    labels: LabelVisibility,
    shown: Mode,
    offered: (Scope, Focus),
) -> TabItem {
    let (icon, selected, label) = match mode {
        Mode::Chats => (IconName::ChatsCircle, IconName::ChatsCircleFill, "Chats"),
        Mode::Files => (IconName::FolderOpen, IconName::FolderOpenFill, "Files"),
        Mode::Changes => (IconName::GitBranch, IconName::GitBranchFill, "Changes"),
    };
    let tab = match (labels, mode == shown) {
        (LabelVisibility::All, _) | (LabelVisibility::ActiveOnly, true) => {
            TabItem::icon(icon, selected).with_label(label)
        },
        (LabelVisibility::ActiveOnly | LabelVisibility::Hidden, _) => TabItem::icon(icon, selected),
    };
    let (scope, focus) = offered;
    if scope.is_available(mode, focus) {
        return tab;
    }
    tab.disabled()
}

fn selector(
    sidebar: Entity<Sidebar>,
    listed: Vec<Mode>,
) -> impl Fn(usize, &mut Window, &mut App) + 'static {
    move |index, window, cx| select(&sidebar, listed.get(index).copied(), window, cx)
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
        let shown = scope.shown(self.mode, focus);
        let labels = LabelVisibility::for_sidebar(width);
        let listed: Vec<Mode> = scope
            .modes()
            .iter()
            .copied()
            .filter(|mode| scope.is_listed(*mode, focus))
            .collect();
        let selected = listed.iter().position(|mode| *mode == shown).unwrap_or(0);
        let items = listed
            .iter()
            .map(|mode| item(*mode, labels, shown, (scope, focus)))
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
    fn choosing_a_mode_in_a_repository_shows_it(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Changes, cx));
        cx.run_until_parked();
        assert_eq!(sidebar.read_with(cx, |this, _| this.mode), Mode::Changes);
    }

    #[gpui::test]
    fn a_mode_the_focus_cannot_use_is_refused(cx: &mut TestAppContext) {
        let data = DemoShell::reference().with_focus(Focus::Nothing);
        let (_, sidebar, cx) = open(cx, data);
        sidebar.update(cx, |this, cx| this.set_mode(Mode::Files, cx));
        assert_eq!(sidebar.read_with(cx, |this, _| this.mode), Mode::Chats);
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
            cx.update(|window, cx| select(&sidebar, Some(mode), window, cx));
            cx.run_until_parked();
        }
        assert!(
            !lit(cx),
            "develop drops the highlight once the tree loses focus"
        );
    }

    #[gpui::test]
    fn a_chat_sidebar_offers_files_and_changes_alone(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open_chat(cx, DemoShell::reference());
        sidebar.update_in(cx, |this, window, cx| {
            this.toggle(window, cx);
            this.set_mode(Mode::Changes, cx);
        });
        cx.run_until_parked();
        let track = cx.debug_bounds("mode-track").expect("the track");
        let first = point(track.left() + track.size.width / 4.0, track.center().y);
        cx.simulate_click(first, gpui::Modifiers::none());
        cx.run_until_parked();
        assert_eq!(sidebar.read_with(cx, |this, _| this.mode), Mode::Files);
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
        let active = item(
            Mode::Files,
            LabelVisibility::ActiveOnly,
            Mode::Files,
            (Scope::Window, Focus::Repository),
        );
        let idle = item(
            Mode::Chats,
            LabelVisibility::ActiveOnly,
            Mode::Files,
            (Scope::Window, Focus::Repository),
        );
        assert_ne!(format!("{active:?}"), format!("{idle:?}"));
    }
}
