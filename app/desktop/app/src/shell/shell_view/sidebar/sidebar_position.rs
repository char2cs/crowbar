use gpui::Context;
use settings::{Key, Read as _, Value};
use sidebar::DockSide;

use crate::shell::shell_view::ShellView;

pub(crate) const SIDEBAR_POSITION: &str = "sidebarPosition";

fn dock_of(stored: Option<&Value>) -> DockSide {
    match stored.and_then(Value::as_text) {
        Some("right") => DockSide::Right,
        _ => DockSide::Left,
    }
}

fn stored_as(side: DockSide) -> Value {
    let name = match side {
        DockSide::Left => "left",
        DockSide::Right => "right",
    };
    Value::Text(name.into())
}

impl ShellView {
    pub(crate) fn set_sidebar_side(
        &mut self,
        side: DockSide,
        cx: &mut Context<'_, Self>,
    ) {
        self.write_setting((SIDEBAR_POSITION, stored_as(side)), cx);
    }

    pub(crate) fn apply_sidebar_position(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(backend) = self.settings_backend() else {
            return;
        };
        let side = dock_of(backend.get(&Key::new(SIDEBAR_POSITION)).as_ref());
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.dock_to(side, cx));
        self.pane_area.pips.dock_to(side, cx);
    }
}

#[cfg(test)]
mod tests {
    use crate::shell::ports::preferences_store::PreferencesStore as _;
    use crate::shell::shell_view::tests::open_shell;
    use gpui::{TestAppContext, VisualTestContext};
    use layout::TabId;
    use sidebar::Command;

    use super::*;
    use crate::shell::shell_state::host::seat::Seat;
    use crate::shell::shell_view::pips::test_support::{float, tabs, with_two_tabs};
    use crate::shell::shell_view::tests::{Opened, open_started_shell};

    #[gpui::test]
    fn the_menu_s_side_is_written_and_the_sidebar_docks_there(cx: &mut TestAppContext) {
        let mut opened = open_started_shell(cx);
        let cases = [(DockSide::Right, "right"), (DockSide::Left, "left")];
        for (side, name) in cases {
            let (stored, docked) = asked_to_dock(&mut opened, side);
            assert_eq!(stored, Some(Value::Text(name.into())), "written");
            assert_eq!(docked, side, "docked");
        }
    }

    fn asked_to_dock(
        opened: &mut Opened,
        side: DockSide,
    ) -> (Option<Value>, DockSide) {
        let command = Command::SetSidebarSide(side);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_sidebar_command(&command, window, cx);
        });
        opened.window.run_until_parked();
        shell.update(&mut opened.window, |shell, cx| {
            let backend = shell.settings_backend().expect("settings");
            let stored = backend.get(&Key::new(SIDEBAR_POSITION));
            (stored, shell.sidebar.read(cx).preferences().side)
        })
    }

    const AREA: layout::Rect = layout::Rect {
        x: 0.0,
        y: 0.0,
        width: 600.0,
        height: 600.0,
    };

    fn floating_sidebar(
        opened: &mut Opened,
        tab: TabId,
        pip: &mut VisualTestContext,
    ) -> (DockSide, bool, [bool; 2]) {
        pip.simulate_resize(gpui::size(gpui::px(1200.0), gpui::px(800.0)));
        pip.run_until_parked();
        let stage = pip.debug_bounds("workspace-stage").expect("a stage");
        let at_corner = stage.left() == gpui::px(0.0);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            let sidebar = shell.sidebar_of(Seat::Pinned(tab));
            let side = sidebar.read(cx).preferences().side;
            let layouts = shell.every_layout();
            let view = layouts.last().expect("a floating layout").read(cx);
            let radius = view.holes(AREA).first().expect("a page").radius;
            let rounded = [radius.top_left > 0.0, radius.top_right > 0.0];
            (side, at_corner, rounded)
        })
    }

    #[gpui::test]
    fn a_floating_window_s_sidebar_opens_on_the_chosen_side_and_follows_it(
        cx: &mut TestAppContext
    ) {
        let mut opened = with_two_tabs(cx);
        let tab = tabs(&opened)[0];
        asked_to_dock(&mut opened, DockSide::Right);
        let mut pip = float(&mut opened, tab);
        let shell = opened.shell.clone();
        shell.update_in(&mut pip, |shell, window, cx| {
            let sidebar = shell.sidebar_of(Seat::Pinned(tab)).clone();
            sidebar.update(cx, |sidebar, cx| sidebar.toggle(window, cx));
        });
        let right = floating_sidebar(&mut opened, tab, &mut pip);
        assert_eq!(
            right,
            (DockSide::Right, true, [false, true]),
            "opened right"
        );
        asked_to_dock(&mut opened, DockSide::Left);
        let left = floating_sidebar(&mut opened, tab, &mut pip);
        assert_eq!(left, (DockSide::Left, false, [true, false]), "moved left");
    }

    #[test]
    fn only_right_docks_the_sidebar_to_the_right() {
        let right = Value::Text("right".into());
        let left = Value::Text("left".into());
        let odd = Value::Text("middle".into());
        let cases = [
            (Some(&right), DockSide::Right),
            (Some(&left), DockSide::Left),
            (Some(&odd), DockSide::Left),
            (None, DockSide::Left),
        ];
        for (stored, expected) in cases {
            assert_eq!(dock_of(stored), expected, "{stored:?}");
        }
    }

    #[gpui::test]
    fn hiding_the_sidebar_is_kept_by_the_shells_own_preferences_store(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell
                    .sidebar
                    .update(cx, |sidebar, cx| sidebar.toggle(window, cx));
            });
        opened.window.run_until_parked();
        let kept = opened.preferences.load().unwrap().panel().visibility();
        assert_eq!(kept, ::sidebar::Visibility::Closed);
    }
}
