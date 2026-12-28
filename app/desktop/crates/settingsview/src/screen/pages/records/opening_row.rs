use gpui::prelude::FluentBuilder as _;
use gpui::{
    App, Div, ElementId, FocusHandle, InteractiveElement as _, IntoElement,
    StatefulInteractiveElement as _, Styled as _, Window,
};
use settings::PageId;
use ui::{ClickTarget as _, HoverFill, Modality, Surface, Theme, focus_ring, radius};

use crate::frame::Frame;
use crate::interaction::Intent;

pub(crate) fn opening_row(
    frame: &Frame<'_>,
    (id, row): (ElementId, Div),
    page: &PageId,
    (window, cx): (&mut Window, &mut App),
) -> impl IntoElement + use<> {
    let palette = Theme::of(window, cx).palette(Surface::Window);
    let focus = kept_focus(&id, window, cx);
    let rung = Modality::rings(&focus, window, cx);
    HoverFill::new(id, palette.muted())
        .apply(row, (window, cx))
        .cursor_pointer()
        .track_focus(&focus)
        .when(rung, |row| {
            row.rounded(radius::SM).shadow(focus_ring(&palette))
        })
        .on_click(frame.sink.send(Intent::Select(page.clone())))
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
    use gpui::{Keystroke, Modifiers, TestAppContext, VisualTestContext};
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

    #[gpui::test]
    fn a_focused_row_opens_with_enter_and_its_focused_switch_only_flips(cx: &mut TestAppContext) {
        let (harness, cx) = open_extension_page(cx, "extensions", listed());
        harness
            .view
            .update_in(cx, |view, window, cx| view.focus(window, cx));
        cx.run_until_parked();
        let mut enter_after = |tabs: usize| {
            run(&harness, Intent::Select("extensions".into()), cx);
            harness
                .view
                .update_in(cx, |view, window, cx| view.focus(window, cx));
            for _ in 0..tabs {
                cx.simulate_keystrokes("tab");
            }
            cx.simulate_keystrokes("enter");
            let keystroke = Keystroke::parse("enter").unwrap();
            cx.simulate_event(gpui::KeyUpEvent { keystroke });
            cx.run_until_parked();
            (page(&harness, cx), harness.backend.commands().len())
        };
        let opened = enter_after(1);
        assert_eq!(opened, (Some("extension-git".to_owned()), 0));
        let flipped = enter_after(2);
        assert_eq!(flipped, (Some("extensions".to_owned()), 1));
    }
}
