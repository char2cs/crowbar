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
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::Command;

    use super::*;
    use crate::shell::shell_view::test_support::{Opened, open_started_shell};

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
}
