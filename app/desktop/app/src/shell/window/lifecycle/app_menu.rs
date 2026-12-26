use gpui::{App, KeyBinding, Menu, MenuItem, OsAction, SystemMenuType, WindowHandle, actions};

use crate::shell::shell_view::ShellView;

actions!(crowbar_menu, [Quit, Cut, Copy, Paste, SelectAll]);

const APP_MENU: &str = "Crowbar";
const EDIT_MENU: &str = "Edit";
const QUIT_CHORD: &str = "cmd-q";
const PAGE_EDIT: &str = "CrowbarPageEdit";

pub(crate) fn install(
    cx: &mut App,
    window: WindowHandle<ShellView>,
) {
    cx.on_action(move |_: &Quit, cx| cx.defer(move |cx| quit_through(window, cx)));
    cx.bind_keys([KeyBinding::new(QUIT_CHORD, Quit, None)]);
    cx.bind_keys(edit_bindings());
    cx.set_menus(menus());
}

fn quit_through(
    window: WindowHandle<ShellView>,
    cx: &mut App,
) {
    let asked = window.update(cx, |shell, _, cx| shell.request_quit(cx));
    if let Err(error) = asked {
        tracing::warn!(%error, "no window to ask before quitting");
        cx.quit();
    }
}

pub(crate) fn quit_on_signal(cx: &mut App) {
    let mut windows = cx.windows().into_iter();
    let shell = windows.find_map(|window| window.downcast::<ShellView>());
    let told = shell.map(|window| window.update(cx, |shell, _, cx| shell.quit_on_signal(cx)));
    if !matches!(told, Some(Ok(()))) {
        cx.quit();
    }
}

fn edit_bindings() -> Vec<KeyBinding> {
    let scope = Some(PAGE_EDIT);
    vec![
        KeyBinding::new("cmd-x", Cut, scope),
        KeyBinding::new("cmd-c", Copy, scope),
        KeyBinding::new("cmd-v", Paste, scope),
        KeyBinding::new("cmd-a", SelectAll, scope),
    ]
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
                MenuItem::os_action("Select All", SelectAll, OsAction::SelectAll),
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

    #[gpui::test]
    fn every_edit_item_has_a_shortcut_scoped_away_from_gpui(cx: &mut gpui::TestAppContext) {
        cx.update(|cx| cx.bind_keys(edit_bindings()));
        let edit = menus().remove(1);
        for item in &edit.items {
            assert_eq!(cx.update(|cx| scoped_binding(item, cx)), Some(true));
        }
    }

    fn scoped_binding(
        item: &MenuItem,
        cx: &App,
    ) -> Option<bool> {
        let MenuItem::Action { action, .. } = item else {
            return None;
        };
        let keymap = cx.key_bindings();
        let keymap = keymap.borrow();
        let binding = keymap.bindings_for_action(action.as_ref()).next();
        binding.map(|binding| binding.predicate().is_some())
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
    fn the_edit_menu_carries_the_editing_os_actions() {
        let edit = menus().remove(1);
        let os_actions = edit.items.iter().filter(|item| has_os_action(item)).count();
        assert_eq!(os_actions, 4);
    }
}
