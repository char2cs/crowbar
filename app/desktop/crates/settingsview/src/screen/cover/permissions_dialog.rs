use std::rc::Rc;

use gpui::{
    App, Div, InteractiveElement as _, IntoElement, ParentElement as _, Pixels,
    StatefulInteractiveElement as _, Styled as _, Window, div, px,
};
use settings::{ExtensionSection, PermissionSheet, Record};
use ui::{Button, Dialog, DialogSize, DialogStyle, Float, Portal, Theme};

use crate::interaction::Intent;
use crate::interaction::Sink;
use crate::screen::pages::records::{RowShape, action_buttons, note_text, record_text, row_shell};

const INSET: Pixels = px(24.0);
const NOTE_FOOT: Pixels = px(6.0);
const LIST_FOOT: Pixels = px(18.0);
const AROUND_THE_LIST: Pixels = px(250.0);
const LIST_MIN: Pixels = px(88.0);

pub(crate) fn permissions_dialog(
    (extension, sheet): (&str, PermissionSheet),
    sink: &Sink,
) -> impl IntoElement + use<> {
    let source = ExtensionSection::Permissions.source(extension);
    let (sheet, sink) = (Rc::new(sheet), sink.clone());
    Portal::window("settings-permissions", move |window, cx| {
        dialog((&source, &sheet), &sink, (window, cx))
    })
    .float(Float::Modal)
}

fn dialog(
    (source, sheet): (&str, &PermissionSheet),
    sink: &Sink,
    (window, cx): (&Window, &App),
) -> Dialog {
    let close = sink.clone();
    let done = Button::new("settings-permissions-done", "Done")
        .on_click(sink.send(Intent::ClosePermissions));
    Dialog::new("settings-permissions")
        .title(format!("{} permissions", sheet.name))
        .style(DialogStyle::Plain)
        .size(DialogSize::Base)
        .body(body((source, sheet), sink, (window, cx)))
        .footer(
            div()
                .debug_selector(|| "permissions-done".to_owned())
                .child(done),
        )
        .on_close(move |window, cx| close.deliver(Intent::ClosePermissions, (window, cx)))
}

fn body(
    (source, sheet): (&str, &PermissionSheet),
    sink: &Sink,
    (window, cx): (&Window, &App),
) -> Div {
    let theme = Theme::of(window, cx);
    let room = window.viewport_size().height - AROUND_THE_LIST;
    let note = sheet.note.as_deref().map(|text| {
        div()
            .debug_selector(|| "permissions-note".to_owned())
            .pb(NOTE_FOOT)
            .child(note_text(text, window, cx))
    });
    let rows = sheet
        .permissions
        .iter()
        .map(|record| permission_row(sink, (source, record), &theme));
    let list = div()
        .id("settings-permissions-list")
        .debug_selector(|| "permissions-list".to_owned())
        .max_h(room.max(LIST_MIN))
        .overflow_y_scroll()
        .children(rows);
    div().px(INSET).pb(LIST_FOOT).children(note).child(list)
}

fn permission_row(
    sink: &Sink,
    (source, record): (&str, &Record),
    theme: &Theme,
) -> Div {
    let shape = match record.lines() {
        [] => RowShape::Slim,
        _ => RowShape::Tall,
    };
    row_shell((source, record.id()), shape, theme)
        .child(record_text(source, record, theme))
        .children(action_buttons(sink, (source, record)))
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::{Line, RecordAction, Tone};

    use super::*;
    use crate::test_support::measure;

    #[gpui::test]
    fn an_approved_permission_is_a_slim_row_and_one_with_words_a_tall_one(cx: &mut TestAppContext) {
        let approved = Record::new("mcp", "Give agents its tools")
            .action(RecordAction::text("revoke", "Revoke"));
        let missing = Record::new("net", "Connect to github.com")
            .line(Line::plain("Needs approval").toned(Tone::Warning))
            .action(RecordAction::text("approve", "Approve"));
        let heights = [approved, missing].map(|record| {
            let bounds = measure(cx, move |window, cx| {
                let sink = Sink::new(|_, _, _| {});
                let row = permission_row(&sink, ("list", &record), &Theme::of(window, cx));
                div().w(px(460.0)).child(row)
            });
            f32::from(bounds.size.height)
        });
        assert_eq!(heights, [44.0, 52.0]);
    }
}
