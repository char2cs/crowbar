use gpui::{
    AnyElement, App, InteractiveElement as _, IntoElement, ParentElement as _, Pixels, Styled as _,
    Window, div, px,
};
use settings::EngineHost;
use ui::text_size;
use ui::{DropdownMenu, Icon, IconName, MenuAction, MenuItem, Surface, Theme, Tooltip};

use crate::frame::Frame;
use crate::interaction::Intent;
use crate::interaction::Sink;

const HEIGHT: Pixels = px(22.0);
const INSET: Pixels = px(6.0);
const GAP: Pixels = px(3.0);
const RADIUS: Pixels = px(7.0);
const TEXT: gpui::Rems = text_size::of(12.0);
const CARET: Pixels = px(12.0);
const NAME_ROOM: Pixels = px(110.0);
const TIP: &str = "Choose the host these settings apply to";

pub(super) fn host_menu(
    frame: &Frame<'_>,
    window: &Window,
    cx: &App,
) -> Option<AnyElement> {
    let chosen = frame.state.engine_host()?;
    let items: Vec<MenuItem> = frame
        .state
        .engine_hosts()
        .iter()
        .map(|host| entry(frame.sink, host, chosen))
        .collect();
    let tipped = Tooltip::new("engine-host-tip", TIP, chip(&chosen.name, window, cx));
    Some(DropdownMenu::new("engine-host", tipped, items).into_any_element())
}

fn entry(
    sink: &Sink,
    host: &EngineHost,
    chosen: &EngineHost,
) -> MenuItem {
    let (sink, id) = (sink.clone(), host.id.clone());
    let action = MenuAction::new(host.name.clone(), move |window, cx| {
        sink.deliver(Intent::ChooseEngineHost(id.clone()), (window, cx));
    });
    if host.id == chosen.id {
        return MenuItem::Action(action.checked());
    }
    MenuItem::Action(action)
}

fn chip(
    name: &str,
    window: &Window,
    cx: &App,
) -> impl IntoElement + use<> {
    let theme = Theme::of(window, cx);
    let palette = theme.palette(Surface::Window);
    let label = div()
        .max_w(NAME_ROOM)
        .overflow_hidden()
        .whitespace_nowrap()
        .text_ellipsis()
        .child(name.to_owned());
    div()
        .debug_selector(|| "engine-host-chip".to_owned())
        .flex()
        .items_center()
        .gap(GAP)
        .h(HEIGHT)
        .px(INSET)
        .rounded(RADIUS)
        .bg(palette.muted())
        .cursor_pointer()
        .font_family(theme.ui_family())
        .text_size(TEXT)
        .text_color(palette.foreground())
        .child(label)
        .child(Icon::new(IconName::CaretUpDown).size(CARET))
}

#[cfg(test)]
mod tests {
    use gpui::{Modifiers, TestAppContext, VisualTestContext};

    use crate::test_support::{Harness, inspect, open};

    fn chosen(
        harness: &Harness,
        cx: &mut VisualTestContext,
    ) -> Option<String> {
        inspect(harness, cx, |view| {
            view.state.engine_host().map(|host| host.id.clone())
        })
    }

    #[gpui::test]
    fn choosing_from_the_engine_heading_moves_the_pages_to_that_host(cx: &mut TestAppContext) {
        let popped = ui::testing::answer_menus(cx, |entries| {
            ui::testing::entry_labelled(entries, "This computer")
        });
        let (harness, cx) = open(cx, "providers");
        let chip = cx.debug_bounds("engine-host-chip").expect("the chip");
        assert_eq!(f32::from(chip.size.height), 22.0);
        cx.simulate_click(chip.center(), Modifiers::none());
        cx.run_until_parked();
        let checked: Vec<bool> = popped
            .borrow()
            .iter()
            .flat_map(|request| request.entries.iter())
            .map(|entry| matches!(entry, ui::NativeEntry::Item { checked: true, .. }))
            .collect();
        assert_eq!(checked, [false, true]);
        assert_eq!(chosen(&harness, cx).as_deref(), Some("local"));
    }

    #[gpui::test]
    fn a_narrow_rail_has_no_host_chip(cx: &mut TestAppContext) {
        let (_, cx) = open(cx, "providers");
        cx.simulate_resize(gpui::size(gpui::px(500.0), gpui::px(900.0)));
        cx.run_until_parked();
        assert!(cx.debug_bounds("engine-host-chip").is_none());
    }
}
