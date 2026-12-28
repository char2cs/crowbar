pub(super) mod agent;
pub(super) mod spot;
pub(super) mod users;

use gpui::{Pixels, Point, ScrollDelta, ScrollEvent, TestAppContext, TouchPhase, point, px};
use keymap::ContextualCommand;

use crate::panes::surface::kinds::core::core_panes;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::test_support::{
    Opened, open_started_shell, own_keyboard_by_page, register_chat, shown_and_focused,
};

fn is_terminal(
    layout: &layout::Layout,
    pane: &protocol::PaneId,
) -> bool {
    let kind = layout.pane(pane).map(|instance| instance.type_id.as_str());
    kind == Some(core_panes::TERMINAL)
}

pub(super) fn terminals(shell: &ShellView) -> Vec<protocol::PaneId> {
    let layout = shell.state.layout();
    let tab = shell
        .state
        .showing()
        .map_or_else(Vec::new, layout::Tab::pane_ids);
    tab.into_iter()
        .filter(|pane| is_terminal(layout, pane))
        .collect()
}

#[derive(Clone, Copy)]
pub(super) enum Summon {
    Pull,
    SpaceButton,
    HostButton,
    SearchKey,
}

pub(super) fn with_a_page_typing(cx: &mut TestAppContext) -> Opened {
    let mut opened = open_started_shell(cx);
    register_chat(&mut opened);
    opened.shell.update(&mut opened.window, |shell, cx| {
        shell.data.list_projects(&["p1"]);
        shell.data.list_chat(("p1", "t1"), "t1");
        shell.data.sync_projects();
        shell.on_data_changed(cx);
    });
    opened
        .window
        .update(|_, cx| cx.set_global(ui::Motion::reduced()));
    own_keyboard_by_page(&mut opened);
    opened
}

pub(super) fn page_holds_keys(opened: &mut Opened) -> bool {
    let pane = opened.pane.clone();
    shown_and_focused(opened, &pane).1
}

pub(super) fn centre(
    opened: &mut Opened,
    control: &'static str,
) -> Point<Pixels> {
    let bounds = opened.window.debug_bounds(control).expect(control);
    bounds.center()
}

fn scroll(
    opened: &mut Opened,
    at: Point<Pixels>,
    (touch_phase, down): (TouchPhase, f32),
) {
    opened.window.simulate_event(ScrollEvent {
        position: at,
        delta: ScrollDelta::Pixels(point(px(0.0), px(down))),
        touch_phase,
        ..ScrollEvent::default()
    });
    opened.window.run_until_parked();
}

pub(super) fn summon(
    opened: &mut Opened,
    how: Summon,
) {
    match how {
        Summon::Pull => {
            let at = centre(opened, "sidebar-header") + point(px(0.0), px(200.0));
            scroll(opened, at, (TouchPhase::Started, 0.0));
            scroll(opened, at, (TouchPhase::Moved, 125.0));
            scroll(opened, at, (TouchPhase::Ended, 0.0));
        },
        Summon::SpaceButton => click_on(opened, "space-button"),
        Summon::HostButton => click_on(opened, "sidebar-hosts"),
        Summon::SearchKey => press_search_key(opened),
    }
}

fn press_search_key(opened: &mut Opened) {
    let shell = opened.shell.clone();
    shell.update_in(&mut opened.window, |shell, window, cx| {
        shell.run_contextual(ContextualCommand::Search, window, cx);
    });
    opened.window.run_until_parked();
}

pub(super) fn click_on(
    opened: &mut Opened,
    control: &'static str,
) {
    let at = centre(opened, control);
    opened.window.simulate_click(at, gpui::Modifiers::none());
    opened.window.run_until_parked();
}

pub(super) fn typed_into_search(opened: &mut Opened) -> bool {
    opened.window.simulate_input("t");
    opened.window.run_until_parked();
    opened.window.debug_bounds("space-search-clear").is_some()
}

pub(super) fn open_under_it(opened: &mut Opened) {
    opened.shell.update(&mut opened.window, |shell, cx| {
        shell.state.give_keyboard_to_pane();
        shell.refresh(cx);
    });
    opened.window.run_until_parked();
}

pub(super) fn press_into_the_page(opened: &mut Opened) {
    let pane = opened.pane.clone();
    let text = r#"{"sdk":1,"kind":"shell.focus"}"#.to_owned();
    let pressed = panehost::IpcMessage { pane, text };
    let shell = opened.shell.clone();
    opened.window.update(|window, cx| {
        shell.update(cx, |shell, cx| shell.on_ipc(pressed, window, cx));
    });
    opened.window.run_until_parked();
}

pub(super) fn press_address_bar(
    opened: &mut Opened,
    browser: &protocol::PaneId,
) {
    let selector: &'static str = format!("pane-part-{browser}").leak();
    let part = opened.window.debug_bounds(selector).expect(selector);
    let at = point(part.center().x, part.top() + px(20.0));
    opened.window.simulate_click(at, gpui::Modifiers::none());
    opened.window.run_until_parked();
}
