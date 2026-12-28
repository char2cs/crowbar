use gpui::{App, Div, InteractiveElement as _, IntoElement, ParentElement as _, Window, div};
use settings::{ExtensionSection, PermissionSheet, Record};
use ui::{Button, Dialog, Float, Portal, Theme};

use crate::interaction::Intent;
use crate::interaction::Sink;
use crate::screen::cover::sheet::Sheet;
use crate::screen::pages::records::{RowShape, action_buttons, note_text, record_text, row_shell};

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
        window: &mut Window,
        cx: &mut App,
    ) -> Dialog {
        let theme = Theme::of(window, cx);
        let note = self.sheet.note.as_deref().map(|text| {
            div()
                .debug_selector(|| "permissions-note".to_owned())
                .child(note_text(text, window, cx))
                .into_any_element()
        });
        let permissions = self.sheet.permissions.iter();
        let done = Button::new("settings-permissions-done", "Done")
            .on_click(self.sink.send(Intent::CloseDialog));
        let sheet = Sheet {
            name: "permissions",
            title: format!("{} permissions", self.sheet.name),
            lead: note,
            content: permissions
                .map(|record| self.row(record, &theme).into_any_element())
                .collect(),
            footer: div()
                .debug_selector(|| "permissions-done".to_owned())
                .child(done),
        };
        sheet.dialog(&self.sink, (window, cx))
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
    use gpui::{Pixels, Styled as _, TestAppContext, px};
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
