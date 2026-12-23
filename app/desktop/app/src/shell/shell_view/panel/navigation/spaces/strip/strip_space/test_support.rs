use std::cell::Cell;
use std::rc::Rc;

use gpui::{Modifiers, MouseButton, TestAppContext};
use layout::Tab;
use ui::NativeEntry;
use ui::testing::{Popped, answer_menus, entry_labelled};

use crate::panes::surface::kinds::core::core_panes::{THREAD_ID, chat_params, chat_type};
use crate::shell::shell_view::test_support::Opened;

pub(super) const SLOTS: [&str; 3] = ["tab-slot-0", "tab-slot-1", "tab-slot-2"];

type Wanted = Rc<Cell<Option<&'static str>>>;

pub(super) struct Menus {
    popped: Popped,
    wanted: Wanted,
}

pub(super) fn menus(cx: &mut TestAppContext) -> Menus {
    let wanted = Wanted::default();
    let read = Rc::clone(&wanted);
    let popped = answer_menus(cx, move |entries| {
        read.take().and_then(|label| entry_labelled(entries, label))
    });
    Menus { popped, wanted }
}

pub(super) fn open_chats(
    opened: &mut Opened,
    chats: &[&str],
) {
    for chat in chats {
        open_one(opened, chat);
    }
    opened.window.run_until_parked();
}

fn open_one(
    opened: &mut Opened,
    chat: &str,
) {
    let view = (chat_type().unwrap(), chat_params(chat).unwrap());
    let shell = opened.shell.clone();
    shell.update(&mut opened.window, |shell, cx| {
        shell.open_from_sidebar(view, cx);
    });
}

fn chats_of(tab: &Tab) -> String {
    let panes = tab.pane_ids().into_iter();
    let chats = panes.filter_map(|pane| tab.pane(&pane)?.params.get(THREAD_ID));
    chats.collect::<Vec<_>>().join("+")
}

pub(super) fn order(opened: &Opened) -> Vec<String> {
    opened.shell.read_with(&opened.window, |shell, _| {
        let tabs = shell.state.layout().tabs().iter();
        tabs.map(chats_of).collect()
    })
}

pub(super) fn right_click(
    opened: &mut Opened,
    slot: usize,
) {
    let at = opened.window.debug_bounds(SLOTS[slot]).expect("a tab");
    let none = Modifiers::none();
    opened
        .window
        .simulate_mouse_down(at.center(), MouseButton::Right, none);
    opened
        .window
        .simulate_mouse_up(at.center(), MouseButton::Right, none);
    opened.window.run_until_parked();
}

pub(super) fn pick(
    opened: &mut Opened,
    menus: &Menus,
    (slot, label): (usize, &'static str),
) {
    menus.wanted.set(Some(label));
    right_click(opened, slot);
    assert_eq!(menus.wanted.get(), None, "the menu was asked");
}

pub(super) fn offered(menus: &Menus) -> Vec<String> {
    let popped = menus.popped.borrow();
    let entries = popped.last().expect("a menu").entries.iter();
    entries.filter_map(shown_as).collect()
}

fn shown_as(entry: &NativeEntry) -> Option<String> {
    let NativeEntry::Item { label, enabled, .. } = entry else {
        return None;
    };
    let mut off = " (off)";
    if *enabled {
        off = "";
    }
    Some(format!("{label}{off}"))
}

pub(super) fn shown(opened: &Opened) -> Option<String> {
    opened.shell.read_with(&opened.window, |shell, _| {
        shell.state.showing().map(chats_of)
    })
}
