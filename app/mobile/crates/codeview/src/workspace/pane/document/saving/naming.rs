use editorview::{Adoption, DocumentRequest, EditorTarget, FileNotice, SaveAsPanes, SavedFile};
use gpui::{Context, Window};
use panehost::PaneSpec;
use protocol::{DocumentPath, PaneId};

use crate::workspace::Workspace;
use crate::workspace::part::trouble::Trouble as _;
use crate::workspace::question::inquiry::Inquiry;

impl Workspace {
    pub(crate) fn name_asked(
        &mut self,
        request: DocumentRequest,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match request {
            DocumentRequest::SaveAsFree { pane, path } => {
                self.editors.save_as(&pane, &path, cx);
            },
            DocumentRequest::SaveAsTaken { pane, path } => {
                self.ask(Inquiry::Name(pane, Some(path)), cx);
            },
            DocumentRequest::SaveAsFailed { pane, reason } => {
                self.refuse_save((&pane, reason), cx);
            },
            DocumentRequest::SavedAs { pane, saved } => self.saved_as((&pane, &saved), window, cx),
            _ => {},
        }
    }

    pub(crate) fn name_file(
        &mut self,
        pane: &PaneId,
        typed: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(chat) = self.editors.untitled_chat(pane) else {
            return;
        };
        let path = match DocumentPath::new(typed.trim()) {
            Ok(path) => path,
            Err(error) => return self.refuse_save((pane, error.to_string()), cx),
        };
        let holders = self.editors.holders((&chat, &path));
        if holders.iter().any(|holder| self.dirty.contains(holder)) {
            self.closing.remove(pane);
            let said = FileNotice::HeldElsewhere { path }.content();
            return self.show_toast(&format!("save:{pane}"), said, cx);
        }
        self.editors.check_name(pane, &path);
    }

    fn saved_as(
        &mut self,
        (untitled, saved): (&PaneId, &SavedFile),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(chat) = self.editors.untitled_chat(untitled) else {
            return;
        };
        let holder = self.file_pane((&chat, &saved.path));
        let Some(holder) = holder else {
            return self.take_name((untitled, saved), &chat, cx);
        };
        let both = SaveAsPanes {
            holder: &holder,
            untitled,
        };
        let adoption = self.editors.adopt((both, saved), cx);
        self.disk_taken(&holder, adoption.took(), cx);
        if matches!(adoption, Adoption::Replaces(_)) {
            self.close_at_once(untitled.clone(), cx);
            self.select(&holder, cx);
            self.editors.focus(&holder, window, cx);
        }
    }

    fn take_name(
        &mut self,
        (untitled, saved): (&PaneId, &SavedFile),
        chat: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let spec = PaneSpec::editor(chat, saved.path.as_str());
        let opened = PaneId::new(self.serials.next_pane());
        let named = spec.and_then(|spec| Ok((spec, opened?)));
        let Some((spec, opened)) = named.or_tell("naming a new file") else {
            return;
        };
        let was_closing = self.closing.remove(untitled);
        let commands = spec.in_place_of(self.layout(), (untitled, opened.clone()));
        self.keep(commands, "naming a new file", cx);
        self.editors.discard_draft(untitled);
        self.editors.rebind((untitled, opened.clone()), saved, cx);
        self.dirty.clear(untitled);
        if self.editors.is_dirty(&opened, cx) {
            return self.turned_dirty(opened, cx);
        }
        if was_closing {
            return self.close_at_once(opened, cx);
        }
        self.apply(Vec::new(), cx);
    }

    pub(crate) fn file_pane(
        &self,
        (chat, path): (&str, &DocumentPath),
    ) -> Option<PaneId> {
        let panes = self.group()?.tabs();
        let holds = |pane: &&PaneId| {
            let target = self.layout().pane(pane).and_then(EditorTarget::of);
            let target = target.filter(|target| target.preview.is_none() && target.chat == chat);
            target.is_some_and(|target| target.file.as_ref() == Some(path))
        };
        panes.iter().find(holds).cloned()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_new_file_asks_for_its_name_and_keeps_its_place(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open new-file");
        screen.open_file("b.rs");
        screen.press("tab Untitled");
        screen.type_into_file("hello");
        screen.save();
        screen.answer_alert("Save", Some("src/new.rs"));
        screen.come_to_rest();
        assert_eq!(screen.tabs(), ["new.rs", "b.rs"]);
        assert_eq!(screen.written().as_deref(), Some("hello"));
        assert!(!screen.is_marked("new.rs"));
        assert!(screen.saved().pane(&screen.shown_pane()).is_some());
    }

    #[gpui::test]
    fn a_name_that_is_taken_is_asked_for_again(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.documents.holding("taken.rs", "there");
        screen.press("open new-file");
        screen.type_into_file("hello");
        screen.save();
        screen.answer_alert("Save", Some("taken.rs"));
        let again = screen.alert().message.unwrap_or_default();
        assert!(again.contains("taken.rs"), "{again}");
        assert_eq!(screen.written(), None);
    }
}
