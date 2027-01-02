use editorview::{FileQuestion, name_taken};
use gpui::{App, Context};
use protocol::{PaneId, WishAnchor};
use sheet::{Alert, Button, Field, Frame, Request, Role};

use crate::look::button::{AGREE, CANCEL, button};
use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::question::inquiry::Inquiry;
use crate::workspace::question::menu::plain_menu;
use crate::workspace::question::page_menu::groups;

pub(crate) const DISCARD: &str = "discard";
pub(crate) const OPEN_OUTSIDE: &str = "open-outside";
pub(crate) const OPEN_HERE: &str = "open-here";
pub(crate) const COPY: &str = "copy";
const LINKS: [(&str, &str); 3] = [
    (OPEN_OUTSIDE, "Open in Safari"),
    (OPEN_HERE, "Open in Crowbar"),
    (COPY, "Copy Link"),
];

impl Workspace {
    pub(crate) fn ask(
        &mut self,
        inquiry: Inquiry,
        cx: &mut Context<'_, Self>,
    ) {
        let id = self.questions.next_id();
        let request = self.request_of(id.clone(), &inquiry, cx);
        self.questions.wait_for(id, inquiry);
        cx.emit(Event::Ask(Box::new(request)));
    }

    fn request_of(
        &self,
        id: String,
        inquiry: &Inquiry,
        cx: &App,
    ) -> Request {
        match inquiry {
            Inquiry::Unsaved(pane) => {
                let names = self.name_of(pane).into_iter().collect();
                let discard = button(DISCARD, "Discard", Role::Dangerous);
                file_alert(id, &FileQuestion::Unsaved { names }, Some(discard))
            },
            Inquiry::Recreate(pane) => {
                let name = self.editors.file_name(pane).unwrap_or_default();
                file_alert(id, &FileQuestion::Recreate { name }, None)
            },
            Inquiry::Name(pane, taken) => self.name_alert(id, (pane, taken.as_ref())),
            Inquiry::Line(pane) => self.line_alert(id, pane, cx),
            Inquiry::File(inquiry) => Request::Alert(inquiry.alert(id)),
            Inquiry::Upload(upload) => {
                let sheet = upload.sheet();
                Request::Show { id, sheet }
            },
            Inquiry::Link { at, .. } => plain_menu(id, spot(*at), LINKS.into_iter()),
            Inquiry::EditFile {
                around, offered, ..
            } => plain_menu(id, *around, offered.iter().map(|edit| edit.words())),
            Inquiry::EditTerminal { at, offered, .. } => {
                let at = sheet::Point { x: at.0, y: at.1 };
                plain_menu(id, spot(at), offered.iter().map(|edit| edit.words()))
            },
            Inquiry::PageMenu(ask) => Request::Menu {
                id,
                anchor: self.frame_in(&ask.pane, touched(ask.at)),
                groups: groups(&ask.entries),
            },
        }
    }

    fn line_alert(
        &self,
        id: String,
        pane: &PaneId,
        cx: &App,
    ) -> Request {
        let view = self.editors.view(pane);
        let hint = view.map(|view| view.read(cx).target_of("", cx).label().to_owned());
        let field = Field {
            text: String::new(),
            placeholder: Some("Line".to_owned()),
        };
        Request::Alert(Alert {
            id,
            title: "Go to Line".to_owned(),
            message: hint,
            field: Some(field),
            buttons: vec![cancel_button(), button(AGREE, "Go", Role::Main)],
        })
    }

    fn name_alert(
        &self,
        id: String,
        (pane, taken): (&PaneId, Option<&protocol::DocumentPath>),
    ) -> Request {
        let name = self.name_of(pane).unwrap_or_default();
        let text = taken.map_or(name, |path| path.as_str().to_owned());
        let field = Field {
            text,
            placeholder: Some("Path in the folder".to_owned()),
        };
        Request::Alert(Alert {
            id,
            title: "Save as".to_owned(),
            message: taken.map(name_taken),
            field: Some(field),
            buttons: vec![cancel_button(), button(AGREE, "Save", Role::Main)],
        })
    }
}

fn cancel_button() -> Button {
    button(CANCEL, "Cancel", Role::Cancel)
}

fn file_alert(
    id: String,
    question: &FileQuestion,
    other: Option<Button>,
) -> Request {
    let cancel = cancel_button();
    let agree = button(AGREE, question.agreement(), Role::Main);
    let buttons = [Some(cancel), other, Some(agree)];
    Request::Alert(Alert {
        id,
        title: question.title().unwrap_or_default(),
        message: Some(question.message()),
        field: None,
        buttons: buttons.into_iter().flatten().collect(),
    })
}

fn touched((x, y): (f64, f64)) -> WishAnchor {
    WishAnchor {
        x,
        y,
        width: 1.0,
        height: 1.0,
    }
}

fn spot(at: sheet::Point) -> Frame {
    Frame {
        x: at.x,
        y: at.y,
        width: 1.0,
        height: 1.0,
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn closing_a_changed_file_asks_with_the_desktop_s_words(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.type_into_file("x");
        screen.press("close a.rs");
        let alert = screen.alert();
        assert_eq!(alert.title, "Unsaved Changes");
        let message = alert.message.unwrap_or_default();
        assert_eq!(
            message,
            "a.rs has unsaved changes. Do you want to save before closing?"
        );
        let buttons: Vec<_> = alert.buttons.iter().map(|it| it.title.as_str()).collect();
        assert_eq!(buttons, ["Cancel", "Discard", "Save"]);
    }
}
