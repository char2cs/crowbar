use gpui::prelude::FluentBuilder as _;
use gpui::{
    App, Div, ElementId, FocusHandle, InteractiveElement as _, Pixels, Stateful,
    StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use ui::{ClickTarget as _, HoverFill, Modality, Surface, Theme, focus_ring, radius};

use crate::interaction::Intent;
use crate::interaction::Sink;

const PAST_THE_TEXT: Pixels = px(8.0);

pub(crate) fn opening_row(
    placed: (ElementId, Div),
    opens: (&Sink, Intent),
    (window, cx): (&mut Window, &mut App),
) -> Stateful<Div> {
    let ((id, row), (sink, intent)) = (placed, opens);
    let selector = format!("fill-{id}");
    let palette = Theme::of(window, cx).palette(Surface::Window);
    let focus = kept_focus(&id, window, cx);
    let rung = Modality::rings(&focus, window, cx);
    let fill = div()
        .debug_selector(move || selector)
        .absolute()
        .top_0()
        .bottom_0()
        .left(-PAST_THE_TEXT)
        .right(-PAST_THE_TEXT)
        .rounded(radius::MD)
        .when(rung, |fill| fill.shadow(focus_ring(&palette)));
    HoverFill::new(id, palette.muted())
        .apply_to_part(row.relative(), fill, (window, cx))
        .cursor_pointer()
        .track_focus(&focus)
        .on_click(sink.send(intent))
        .click_target()
}

fn kept_focus(
    id: &ElementId,
    window: &mut Window,
    cx: &mut App,
) -> FocusHandle {
    let key = (id.clone(), "focus");
    let focus = window.use_keyed_state(key, cx, |_, cx| cx.focus_handle().tab_stop(true));
    focus.read(cx).clone()
}

#[cfg(test)]
mod tests {
    use gpui::{Keystroke, Modifiers, TestAppContext, VisualTestContext, px};
    use settings::{EXTENSION_RECORDS, PageId, Record, RecordAction, RecordCommand, RecordFlag};

    use crate::interaction::Intent;
    use crate::test_support::{Harness, inspect, run};

    use crate::screen::pages::records::test_support::open_extension_page;

    fn listed() -> Vec<Record> {
        let row = |id: &str, name: &str| {
            Record::new(id, name)
                .flag(RecordFlag::new("enabled", "Enabled").on())
                .opening(PageId::of_extension(id))
        };
        vec![
            row("git", "Git"),
            row("dw", "Workflows").action(RecordAction::text("approve:mcp", "Approve")),
        ]
    }

    fn page(
        harness: &Harness,
        cx: &mut VisualTestContext,
    ) -> Option<String> {
        inspect(harness, cx, |view| {
            view.state.page().map(|page| page.id().to_string())
        })
    }

    fn press(
        cx: &mut VisualTestContext,
        selector: &'static str,
    ) {
        let target = cx.debug_bounds(selector).unwrap();
        cx.simulate_click(target.center(), Modifiers::none());
        cx.run_until_parked();
    }

    #[gpui::test]
    fn a_press_anywhere_on_the_row_opens_its_page(cx: &mut TestAppContext) {
        for selector in [
            "record-title-extensions-dw",
            "record-extensions-dw",
            "record-chevron-extensions-dw",
        ] {
            let (harness, cx) = open_extension_page(cx, "extensions", listed());
            press(cx, selector);
            let opened = page(&harness, cx);
            assert_eq!(opened.as_deref(), Some("extension-dw"), "{selector}");
        }
    }

    #[gpui::test]
    fn the_fill_runs_8_past_the_row_while_its_text_and_line_stay_with_the_page(
        cx: &mut TestAppContext
    ) {
        let (_harness, cx) = open_extension_page(cx, "extensions", listed());
        let fill = cx.debug_bounds("fill-record-extensions-dw").unwrap();
        let row = cx.debug_bounds("record-extensions-dw").unwrap();
        let page = cx.debug_bounds("page-title").unwrap();
        let text = cx.debug_bounds("record-title-extensions-dw").unwrap();
        let chevron = cx.debug_bounds("record-chevron-extensions-dw").unwrap();
        assert_eq!((row.left(), row.right()), (page.left(), page.right()));
        assert_eq!((text.left(), chevron.right()), (row.left(), row.right()));
        assert_eq!(row.left() - fill.left(), px(8.0));
        assert_eq!(fill.right() - row.right(), px(8.0));
        assert_eq!(fill.top(), row.top());
        assert_eq!(
            row.bottom() - fill.bottom(),
            px(1.0),
            "the line shows under it"
        );
    }

    #[gpui::test]
    fn the_switch_and_the_buttons_of_a_row_do_not_open_it(cx: &mut TestAppContext) {
        let (harness, cx) = open_extension_page(cx, "extensions", listed());
        press(cx, "flag-dw-enabled");
        press(cx, "record-action-dw-approve:mcp");
        assert_eq!(page(&harness, cx).as_deref(), Some("extensions"));
        let off = RecordCommand::SetFlag {
            flag: "enabled".to_owned(),
            on: false,
        };
        let approve = RecordCommand::Run {
            action: "approve:mcp".to_owned(),
        };
        let sent = |command| (EXTENSION_RECORDS.to_owned(), "dw".to_owned(), command);
        assert_eq!(harness.backend.commands(), [sent(off), sent(approve)]);
    }

    fn enter_after(
        tabs: &str,
        harness: &Harness,
        cx: &mut VisualTestContext,
    ) -> (Option<String>, usize) {
        let view = &harness.view;
        view.update_in(cx, |view, window, cx| view.focus(window, cx));
        cx.simulate_keystrokes(tabs);
        cx.simulate_keystrokes("enter");
        let keystroke = Keystroke::parse("enter").unwrap();
        cx.simulate_event(gpui::KeyUpEvent { keystroke });
        cx.run_until_parked();
        (page(harness, cx), harness.backend.commands().len())
    }

    #[gpui::test]
    fn a_focused_row_opens_with_enter_and_its_focused_switch_only_flips(cx: &mut TestAppContext) {
        let (harness, cx) = open_extension_page(cx, "extensions", listed());
        let opened = enter_after("tab", &harness, cx);
        assert_eq!(opened, (Some("extension-git".to_owned()), 0));
        run(&harness, Intent::Select("extensions".into()), cx);
        let flipped = enter_after("tab tab", &harness, cx);
        assert_eq!(flipped, (Some("extensions".to_owned()), 1));
    }
}
