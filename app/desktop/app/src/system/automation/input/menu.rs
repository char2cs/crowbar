use gpui::{App, OwnedMenu, OwnedMenuItem};

use crate::system::automation::drive::outcome::Outcome;

pub(crate) fn activate(
    path: &[String],
    cx: &mut App,
) -> Outcome {
    let Some(menus) = cx.get_menus() else {
        return Outcome::failed("the platform has no application menu");
    };
    let Some(OwnedMenuItem::Action {
        action,
        disabled: false,
        ..
    }) = find(&menus, path)
    else {
        return Outcome::failed(format!("{path:?} is not an enabled menu item"));
    };
    let action = action.boxed_clone();
    cx.dispatch_action(action.as_ref());
    Outcome::Done
}

fn find<'a>(
    menus: &'a [OwnedMenu],
    path: &[String],
) -> Option<&'a OwnedMenuItem> {
    let (name, rest) = path.split_first()?;
    let menu = menus.iter().find(|menu| menu.name == name.as_str())?;
    within(&menu.items, rest)
}

fn within<'a>(
    items: &'a [OwnedMenuItem],
    path: &[String],
) -> Option<&'a OwnedMenuItem> {
    let (name, rest) = path.split_first()?;
    let item = items
        .iter()
        .find(|item| label(item) == Some(name.as_str()))?;
    if rest.is_empty() {
        return Some(item);
    }
    match item {
        OwnedMenuItem::Submenu(menu) => within(&menu.items, rest),
        _ => None,
    }
}

fn label(item: &OwnedMenuItem) -> Option<&str> {
    match item {
        OwnedMenuItem::Action { name, .. } => Some(name),
        OwnedMenuItem::Submenu(menu) => Some(&menu.name),
        OwnedMenuItem::Separator | OwnedMenuItem::SystemMenu(_) => None,
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;

    use gpui::{Menu, MenuItem, TestAppContext, actions};

    use super::*;

    actions!(menu_probe, [Open, Frozen]);

    fn path(parts: &[&str]) -> Vec<String> {
        parts.iter().map(|part| (*part).to_owned()).collect()
    }

    fn file_menu() -> Menu {
        Menu {
            name: "File".into(),
            disabled: false,
            items: vec![
                MenuItem::separator(),
                MenuItem::action("Open", Open),
                MenuItem::submenu(recent_menu()),
                MenuItem::action("Frozen", Frozen).disabled(true),
            ],
        }
    }

    fn recent_menu() -> Menu {
        Menu {
            name: "Recent".into(),
            disabled: false,
            items: vec![MenuItem::action("Again", Open)],
        }
    }

    fn install(
        cx: &mut TestAppContext,
        opened: &Rc<Cell<u32>>,
    ) {
        let heard = Rc::clone(opened);
        cx.update(|cx| {
            cx.on_action(move |_: &Open, _| heard.set(heard.get() + 1));
            cx.set_menus(vec![file_menu()]);
        });
    }

    #[gpui::test]
    fn an_item_is_activated_by_its_menu_path_through_the_action_the_os_menu_sends(
        cx: &mut TestAppContext
    ) {
        let opened = Rc::new(Cell::new(0));
        install(cx, &opened);
        let cases = [
            (vec!["File", "Open"], 1),
            (vec!["File", "Recent", "Again"], 2),
        ];
        for (parts, heard) in cases {
            let outcome = cx.update(|cx| activate(&path(&parts), cx));
            assert_eq!(outcome, Outcome::Done, "{parts:?}");
            assert_eq!(opened.get(), heard, "{parts:?}");
        }
    }

    #[gpui::test]
    fn a_path_that_is_not_an_enabled_item_is_an_error_naming_it(cx: &mut TestAppContext) {
        let opened = Rc::new(Cell::new(0));
        install(cx, &opened);
        let cases = [
            vec![],
            vec!["File"],
            vec!["Edit", "Open"],
            vec!["File", "Missing"],
            vec!["File", "Open", "Deeper"],
            vec!["File", "Recent"],
            vec!["File", "Frozen"],
        ];
        for parts in cases {
            let outcome = cx.update(|cx| activate(&path(&parts), cx));
            assert_eq!(
                outcome,
                Outcome::failed(format!("{:?} is not an enabled menu item", path(&parts))),
                "{parts:?}"
            );
        }
        assert_eq!(opened.get(), 0, "nothing activated");
    }
}
