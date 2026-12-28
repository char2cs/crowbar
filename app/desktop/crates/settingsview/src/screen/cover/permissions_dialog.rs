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
const TITLE_PULL: Pixels = px(-10.0);
const NOTE_FOOT: Pixels = px(6.0);
const LIST_FOOT: Pixels = px(18.0);
const AROUND_THE_LIST: Pixels = px(250.0);
const LIST_MIN: Pixels = px(88.0);

pub(crate) struct PermissionsDialog {
    source: String,
    sheet: PermissionSheet,
    sink: Sink,
}

impl PermissionsDialog {
    pub(crate) fn new(
        extension: &str,
        sheet: PermissionSheet,
        sink: Sink,
    ) -> Self {
        Self {
            source: ExtensionSection::Permissions.source(extension),
            sheet,
            sink,
        }
    }

    pub(crate) fn over_the_window(self) -> impl IntoElement {
        Portal::window("settings-permissions", move |window, cx| {
            self.dialog(window, cx)
        })
        .float(Float::Modal)
    }

    fn dialog(
        &self,
        window: &Window,
        cx: &App,
    ) -> Dialog {
        let close = self.sink.clone();
        let done = Button::new("settings-permissions-done", "Done")
            .on_click(self.sink.send(Intent::ClosePermissions));
        Dialog::new("settings-permissions")
            .title(format!("{} permissions", self.sheet.name))
            .style(DialogStyle::Plain)
            .size(DialogSize::Base)
            .body(self.body(window, cx))
            .footer(
                div()
                    .debug_selector(|| "permissions-done".to_owned())
                    .child(done),
            )
            .on_close(move |window, cx| close.deliver(Intent::ClosePermissions, (window, cx)))
    }

    fn body(
        &self,
        window: &Window,
        cx: &App,
    ) -> Div {
        let theme = Theme::of(window, cx);
        let room = window.viewport_size().height - AROUND_THE_LIST;
        let note = self.sheet.note.as_deref().map(|text| {
            div()
                .debug_selector(|| "permissions-note".to_owned())
                .pb(NOTE_FOOT)
                .child(note_text(text, window, cx))
        });
        let permissions = self.sheet.permissions.iter();
        let list = div()
            .id("settings-permissions-list")
            .debug_selector(|| "permissions-list".to_owned())
            .max_h(room.max(LIST_MIN))
            .overflow_y_scroll()
            .children(permissions.map(|record| self.row(record, &theme)));
        div()
            .mt(TITLE_PULL)
            .px(INSET)
            .pb(LIST_FOOT)
            .children(note)
            .child(list)
    }

    fn row(
        &self,
        record: &Record,
        theme: &Theme,
    ) -> Div {
        let source = self.source.as_str();
        let shape = match record.lines() {
            [] => RowShape::Slim,
            _ => RowShape::Tall,
        };
        row_shell((source, record.id()), shape, theme)
            .child(record_text(source, record, theme))
            .children(action_buttons(&self.sink, (source, record)))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::{Line, RecordAction, Tone};

    use super::*;
    use crate::test_support::measure;

    fn height(
        cx: &mut TestAppContext,
        record: Record,
    ) -> Pixels {
        let sheet = PermissionSheet {
            name: "Git".to_owned(),
            note: None,
            permissions: Vec::new(),
        };
        let dialog = PermissionsDialog::new("git", sheet, Sink::new(|_, _, _| {}));
        let bounds = measure(cx, move |window, cx| {
            let row = dialog.row(&record, &Theme::of(window, cx));
            div().w(px(460.0)).child(row)
        });
        bounds.size.height
    }

    #[gpui::test]
    fn an_approved_permission_is_a_slim_row_and_one_with_words_a_tall_one(cx: &mut TestAppContext) {
        let approved = Record::new("mcp", "Give agents its tools")
            .action(RecordAction::text("revoke", "Revoke"));
        let missing = Record::new("net", "Connect to github.com")
            .line(Line::plain("Needs approval").toned(Tone::Warning))
            .action(RecordAction::text("approve", "Approve"));
        assert_eq!(height(cx, approved), px(44.0));
        assert_eq!(height(cx, missing), px(52.0));
    }
}
