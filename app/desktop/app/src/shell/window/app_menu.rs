use gpui::{App, KeyBinding, Menu, MenuItem, OsAction, SystemMenuType, WindowHandle, actions};

use crate::shell::shell_view::ShellView;

actions!(crowbar_menu, [Quit, Cut, Copy, Paste]);

const APP_MENU: &str = "Crowbar";
const EDIT_MENU: &str = "Edit";
const QUIT_CHORD: &str = "cmd-q";

// PLATFORM: macos only draws the menu bar; its Edit menu routes Cut, Copy and Paste to a web view.
pub(crate) fn install(
    cx: &mut App,
    window: WindowHandle<ShellView>,
) {
    cx.on_action(move |_: &Quit, cx| cx.defer(move |cx| quit_through(window, cx)));
    cx.bind_keys([KeyBinding::new(QUIT_CHORD, Quit, None)]);
    cx.set_menus(menus());
}

fn quit_through(
    window: WindowHandle<ShellView>,
    cx: &mut App,
) {
    let asked = window.update(cx, |shell, window, cx| {
        window.activate_window();
        shell.request_quit(cx);
    });
    if let Err(error) = asked {
        tracing::warn!(%error, "no window to ask before quitting");
        cx.quit();
    }
}

fn menus() -> Vec<Menu> {
    vec![
        Menu {
            name: APP_MENU.into(),
            disabled: false,
            items: vec![
                MenuItem::os_submenu("Services", SystemMenuType::Services),
                MenuItem::separator(),
                MenuItem::action("Quit Crowbar", Quit),
            ],
        },
        Menu {
            name: EDIT_MENU.into(),
            disabled: false,
            items: vec![
                MenuItem::os_action("Cut", Cut, OsAction::Cut),
                MenuItem::os_action("Copy", Copy, OsAction::Copy),
                MenuItem::os_action("Paste", Paste, OsAction::Paste),
            ],
        },
    ]
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_menu_bar_has_the_app_and_edit_menus() {
        let names: Vec<_> = menus().iter().map(|menu| menu.name.to_string()).collect();
        assert_eq!(names, vec!["Crowbar", "Edit"]);
    }

    fn has_os_action(item: &MenuItem) -> bool {
        matches!(
            item,
            MenuItem::Action {
                os_action: Some(_),
                ..
            }
        )
    }

    #[test]
    fn the_edit_menu_carries_the_clipboard_os_actions() {
        let edit = menus().remove(1);
        let os_actions = edit.items.iter().filter(|item| has_os_action(item)).count();
        assert_eq!(os_actions, 3);
    }
}
