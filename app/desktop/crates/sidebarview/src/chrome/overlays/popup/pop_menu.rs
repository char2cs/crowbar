use gpui::{Context, Pixels, Point, TaskExt as _, Window};
use sidebar::Intent;
use ui::{MenuEdge, NativeEntry, NativeMenu, NativeRequest};

use crate::chrome::overlays::popup::check::Check;
use crate::chrome::overlays::popup::menu_entry::MenuEntry;
use crate::sidebar::Sidebar;

impl Sidebar {
    pub(crate) fn pop_menu(
        (entries, at): (Vec<MenuEntry>, Point<Pixels>),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(native) = NativeMenu::installed(cx) else {
            return;
        };
        if entries.is_empty() {
            return;
        }
        let request = NativeRequest {
            entries: native_entries(&entries),
            at,
            edge: MenuEdge::Start,
        };
        let chosen = native.popup(request, window, cx);
        cx.spawn_in(window, async move |this, cx| {
            let picked = chosen.await;
            let intent = picked.and_then(|path| intent_at(&entries, &path));
            cx.update(|window, cx| this.update(cx, |this, cx| this.menu_closed(intent, window, cx)))
                .flatten()
        })
        .detach_and_log_err(cx);
    }

    fn menu_closed(
        &mut self,
        intent: Option<Intent>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.release_space_menu(cx);
        if let Some(intent) = intent {
            self.apply(intent, window, cx);
        }
    }
}

fn native_entries(entries: &[MenuEntry]) -> Vec<NativeEntry> {
    entries.iter().map(native_entry).collect()
}

fn native_entry(entry: &MenuEntry) -> NativeEntry {
    match entry {
        MenuEntry::Action {
            label,
            checked,
            tooltip,
            ..
        } => NativeEntry::Item {
            label: label.clone().into(),
            enabled: true,
            checked: *checked == Some(Check::On),
            tooltip: tooltip.clone().map(Into::into),
        },
        MenuEntry::Submenu { label, entries, .. } => NativeEntry::Submenu {
            label: label.clone().into(),
            enabled: true,
            entries: native_entries(entries),
        },
        MenuEntry::Unavailable { label, tooltip } => NativeEntry::Item {
            label: label.clone().into(),
            enabled: false,
            checked: false,
            tooltip: tooltip.clone().map(Into::into),
        },
        MenuEntry::Separator => NativeEntry::Separator,
    }
}

fn intent_at(
    entries: &[MenuEntry],
    path: &[usize],
) -> Option<Intent> {
    let (first, rest) = path.split_first()?;
    match entries.get(*first)? {
        MenuEntry::Action { intent, .. } => rest.is_empty().then(|| intent.clone()),
        MenuEntry::Submenu { entries, .. } => intent_at(entries, rest),
        MenuEntry::Separator | MenuEntry::Unavailable { .. } => None,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::prelude::*;

    fn keep() -> Intent {
        Intent::Keep(RowId::from("chat"))
    }

    fn entries() -> Vec<MenuEntry> {
        let rename = MenuEntry::action("Rename", Intent::StartRename(RowId::from("chat")));
        let target = MenuEntry::action("main", keep());
        let move_to = MenuEntry::Submenu {
            label: "Move to…".to_owned(),
            entries: vec![target],
        };
        vec![rename, MenuEntry::Separator, move_to]
    }

    #[test]
    fn the_chosen_path_finds_the_entry_even_inside_a_submenu() {
        assert_eq!(intent_at(&entries(), &[2, 0]), Some(keep()));
        for path in [vec![], vec![1], vec![2], vec![7], vec![0, 0]] {
            assert_eq!(intent_at(&entries(), &path), None, "{path:?}");
        }
    }

    fn drawn(entry: &MenuEntry) -> (bool, Option<String>) {
        match native_entries(std::slice::from_ref(entry)).as_slice() {
            [
                NativeEntry::Item {
                    enabled, tooltip, ..
                },
            ] => (*enabled, tooltip.as_ref().map(ToString::to_string)),
            other => panic!("one item expected, drew {}", other.len()),
        }
    }

    #[test]
    fn entries_are_drawn_with_their_availability_and_tooltip_and_unavailable_ones_send_nothing() {
        let intent = Intent::Send(Command::CancelMove(RowId::from("r")));
        let tip = |text: &str| Some(text.to_owned());
        let cases = [
            (MenuEntry::unavailable("Reopen"), (false, None)),
            (
                MenuEntry::action("Cancel move", intent).with_tooltip("Cancel move - Git".into()),
                (true, tip("Cancel move - Git")),
            ),
            (
                MenuEntry::unavailable("Import").with_tooltip("Import - Git".into()),
                (false, tip("Import - Git")),
            ),
        ];
        for (entry, want) in cases {
            assert_eq!(drawn(&entry), want);
            assert_eq!(intent_at(&[entry], &[0]).is_none(), !want.0);
        }
    }

    #[gpui::test]
    fn an_empty_menu_asks_for_nothing(cx: &mut TestAppContext) {
        let popped = answer_menus_with(cx, None);
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let at = point(px(0.0), px(0.0));
        sidebar.update_in(cx, |_, window, cx| {
            Sidebar::pop_menu((Vec::new(), at), window, cx);
        });
        assert!(popped.borrow().is_empty());
    }

    #[gpui::test]
    fn a_row_menu_asks_for_a_native_menu_and_applies_the_chosen_entry(cx: &mut TestAppContext) {
        let popped = answer_menus_with(cx, Some(vec![0]));
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let at = point(px(10.0), px(10.0));
        sidebar.update_in(cx, |_, window, cx| {
            Sidebar::pop_menu((entries(), at), window, cx);
        });
        cx.run_until_parked();
        let labels = popped
            .borrow()
            .iter()
            .map(|request| menu_labels(&request.entries))
            .collect::<Vec<_>>();
        assert_eq!(labels, [["Rename", "-", "Move to…"]]);
        let renaming = sidebar.read_with(cx, |this, _| this.inline.is_some());
        assert!(renaming, "Rename started");
    }
}
