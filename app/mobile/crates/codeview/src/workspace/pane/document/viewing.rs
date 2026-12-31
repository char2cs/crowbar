use editorview::{DocumentRequest, FileNotice, PaneView};
use gpui::{Context, Window};
use panehost::PaneSpec;
use protocol::{DocumentPath, PaneId};

use crate::workspace::Workspace;
use crate::workspace::part::trouble::Trouble as _;

const OUTSIDE: &str = "definition-outside";

impl Workspace {
    pub(crate) fn view_asked(
        &mut self,
        request: DocumentRequest,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match request {
            DocumentRequest::ShowSource { pane } => self.view_as(&pane, PaneView::Source, cx),
            DocumentRequest::ShowRich { pane } => self.view_as(&pane, PaneView::Rich, cx),
            DocumentRequest::Preview { pane } => {
                let of = self.editors.preview_of(&pane);
                let spec = of.map(|(chat, file, how)| PaneSpec::preview(&chat, (&file, how)));
                spec.map_or_default(|spec| self.open(spec, cx));
            },
            DocumentRequest::Definition { pane, path, at } => {
                self.go_to((&pane, &path, at), window, cx);
            },
            DocumentRequest::DefinitionOutside { path, .. } => {
                let said = FileNotice::OutsideWorkspace { path }.content();
                self.show_toast(OUTSIDE, said, cx);
            },
            other => self.name_asked(other, window, cx),
        }
    }

    fn view_as(
        &mut self,
        pane: &PaneId,
        view: PaneView,
        cx: &mut Context<'_, Self>,
    ) {
        if self.editors.show(pane, view) {
            self.select(pane, cx);
        }
    }

    fn go_to(
        &mut self,
        place: (&PaneId, &str, (u32, u32)),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let (from, path, at) = place;
        let instance = self.layout().pane(from);
        let Some(chat) = instance.and_then(ideshell::file_chat_of) else {
            return;
        };
        let file = DocumentPath::new(path).or_tell("finding a definition");
        let held = file.and_then(|file| self.file_pane((chat, &file)));
        if let Some(pane) = held {
            self.select(&pane, cx);
            return self.editors.reveal((&pane, at), window, cx);
        }
        let line = at.0.saturating_add(1);
        let spec = PaneSpec::editor(chat, path).and_then(|spec| spec.at_line(line));
        self.open(spec, cx);
    }
}

#[cfg(test)]
mod tests {
    use editorview::DocumentRequest;
    use gpui::TestAppContext;
    use panehost::PaneKind;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_document_turns_to_its_source_and_back(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("notes.md");
        let pane = screen.shown_pane();
        assert_eq!(
            screen.kind_of(&pane),
            Some(PaneKind::Web),
            "as on the desktop"
        );
        let source = DocumentRequest::ShowSource { pane: pane.clone() };
        screen.request(source);
        assert_eq!(screen.kind_of(&pane), Some(PaneKind::Native));
        screen.request(DocumentRequest::ShowRich { pane: pane.clone() });
        assert_eq!(screen.kind_of(&pane), Some(PaneKind::Web));
    }

    #[gpui::test]
    fn a_definition_opens_its_file_once(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.documents.holding("b.rs", "one\ntwo");
        screen.open_file("a.rs");
        let pane = screen.shown_pane();
        let wanted = DocumentRequest::Definition {
            pane,
            path: "b.rs".to_owned(),
            at: (1, 0),
        };
        for _ in 0..2 {
            screen.request(wanted.clone());
        }
        assert_eq!(screen.tabs(), ["a.rs", "b.rs"]);
        assert_eq!(screen.selected().as_deref(), Some("b.rs"));
    }
}
