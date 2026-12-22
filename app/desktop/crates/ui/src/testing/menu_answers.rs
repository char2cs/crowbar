use std::cell::RefCell;
use std::rc::Rc;

use gpui::{Task, TestAppContext};

use crate::{MenuPath, NativeEntry, NativeMenu, NativeRequest, PopupMenu};

pub type Popped = Rc<RefCell<Vec<NativeRequest>>>;

pub fn answer_menus(
    cx: &mut TestAppContext,
    pick: impl Fn(&[NativeEntry]) -> Option<MenuPath> + 'static,
) -> Popped {
    let popped = Popped::default();
    let heard = Rc::clone(&popped);
    let popup: PopupMenu = Rc::new(move |request, _, _| {
        let path = pick(&request.entries);
        heard.borrow_mut().push(request);
        Task::ready(path)
    });
    cx.update(|cx| cx.set_global(NativeMenu::new(popup)));
    popped
}

#[must_use]
pub fn entry_labelled(
    entries: &[NativeEntry],
    label: &str,
) -> Option<MenuPath> {
    let is_it = |entry: &NativeEntry| matches!(entry, NativeEntry::Item { label: shown, .. } if shown == label);
    entries.iter().position(is_it).map(|at| vec![at])
}

#[cfg(test)]
mod tests {
    use super::*;

    fn item(label: &'static str) -> NativeEntry {
        NativeEntry::Item {
            label: label.into(),
            enabled: true,
            checked: false,
            tooltip: None,
        }
    }

    #[test]
    fn an_entry_is_found_by_the_label_of_an_item() {
        const CASES: &[(&str, Option<usize>)] =
            &[("Copy", Some(2)), ("Paste", None), ("More", None)];
        let more = NativeEntry::Submenu {
            label: "More".into(),
            enabled: true,
            entries: vec![item("Paste")],
        };
        let entries = [more, NativeEntry::Separator, item("Copy")];
        for &(label, at) in CASES {
            assert_eq!(
                entry_labelled(&entries, label),
                at.map(|at| vec![at]),
                "{label}"
            );
        }
    }

    #[gpui::test]
    fn answering_menus_installs_the_native_menu_and_starts_empty(cx: &mut TestAppContext) {
        let popped = answer_menus(cx, |_| None);
        assert!(popped.borrow().is_empty());
        assert!(cx.update(|cx| cx.has_global::<NativeMenu>()));
    }
}
