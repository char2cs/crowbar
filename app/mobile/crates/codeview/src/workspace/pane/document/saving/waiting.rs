use gpui::Context;
use layout::PaneInstance;
use panehost::chat_of_pane;
use protocol::{PaneId, PaneState};
use serde_json::{Map, Value};
use ui::{ToastContent, ToastKind};

use crate::workspace::Workspace;
use crate::workspace::pane::document::saving::standing::Standing;
use crate::workspace::part::trouble::Trouble as _;

const WAITS: &str = "savesWhenBack";
const MARKING: &str = "marking a file that waits to be saved";

impl Workspace {
    pub(crate) fn wait_to_save(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        self.closing.remove(pane);
        let kept = self.editors.store_draft(pane, cx);
        let mut then = "Save again when it is back.";
        if kept.or_tell("keeping a draft").unwrap_or_default() {
            self.mark_waiting(pane, cx);
            then = "This file is saved when it is back.";
        }
        let text = format!("{} is offline. {then}", self.host());
        let said = ToastContent::new(ToastKind::Info, text);
        self.show_toast(&format!("save:{pane}"), said, cx);
    }

    pub(crate) fn save_waiting(
        &mut self,
        cx: &Context<'_, Self>,
    ) {
        let panes = self.layout().pane_ids();
        let waiting: Vec<PaneId> = panes.filter(|pane| self.waits(pane)).collect();
        self.tried.retain(|pane| waiting.contains(pane));
        for pane in waiting {
            self.try_waiting(&pane, cx);
        }
    }

    fn try_waiting(
        &mut self,
        pane: &PaneId,
        cx: &Context<'_, Self>,
    ) {
        if !self.reaches(pane) {
            self.tried.remove(pane);
            return;
        }
        if !self.dirty.contains(pane) || !self.tried.insert(pane.clone()) {
            return;
        }
        if self.editors.is_comparing(pane) {
            return self.editors.compare(pane, cx);
        }
        self.editors.ask_to_save(pane);
    }

    pub(crate) fn reaches(
        &self,
        pane: &PaneId,
    ) -> bool {
        let chat = chat_of_pane(self.layout(), pane);
        chat.is_some_and(|chat| (self.standing)(&chat) == Standing::Online)
    }

    pub(crate) fn stop_waiting(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.waits(pane) {
            return;
        }
        let unmark = |fields: &mut Map<String, Value>| {
            fields.remove(WAITS);
        };
        self.change_fields(pane, unmark, cx);
    }

    fn mark_waiting(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        let mark = |fields: &mut Map<String, Value>| {
            fields.insert(WAITS.to_owned(), Value::Bool(true));
        };
        self.change_fields(pane, mark, cx);
    }

    fn change_fields(
        &mut self,
        pane: &PaneId,
        change: impl FnOnce(&mut Map<String, Value>),
        cx: &mut Context<'_, Self>,
    ) {
        let fields = self.layout().pane(pane).and_then(fields_of);
        let Some(mut fields) = fields.cloned() else {
            return;
        };
        change(&mut fields);
        let Some(state) = PaneState::new(Value::Object(fields)).or_tell(MARKING) else {
            return;
        };
        self.keep_state((pane, state), MARKING, cx);
    }

    fn waits(
        &self,
        pane: &PaneId,
    ) -> bool {
        let fields = self.layout().pane(pane).and_then(fields_of);
        fields.is_some_and(|fields| fields.contains_key(WAITS))
    }
}

fn fields_of(instance: &PaneInstance) -> Option<&Map<String, Value>> {
    instance.state.as_value().as_object()
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use editorview::FakeDocuments;
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    const PROMISE: &str = "Studio is offline. This file is saved when it is back.";
    const NO_PROMISE: &str = "Studio is offline. Save again when it is back.";

    fn waiting_file(screen: &mut Screen<'_>) {
        screen.open_file("a.rs");
        screen.type_into_file("x");
        screen.go_offline();
        screen.save();
        assert_eq!(screen.written(), None);
        assert_eq!(screen.toasts(), [PROMISE]);
        assert!(screen.is_marked("a.rs"), "it stays unsaved");
    }

    fn type_on_a_full_disk(screen: &mut Screen<'_>) {
        screen.documents.drafts().refuse_writes();
        screen.open_file("a.rs");
        screen.type_into_file("x");
    }

    fn open_a_page(screen: &mut Screen<'_>) {
        screen.press("open git.diff");
    }

    #[gpui::test]
    fn a_file_waits_for_its_own_host(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        waiting_file(&mut screen);
        assert_eq!(screen.text_of("a.rs"), "xsaved", "it stays readable");
        screen.show_thread("t2");
        screen.change();
        assert_eq!(screen.written(), None, "another host is there");
        screen.come_back();
        assert_eq!(screen.written().as_deref(), Some("xsaved"));
        screen.show_thread("t1");
        assert!(!screen.is_marked("a.rs"));
    }

    #[gpui::test]
    fn a_file_still_waits_after_a_restart(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        waiting_file(&mut screen);
        let kept = (
            Rc::<FakeDocuments>::clone(&screen.documents),
            screen.saved(),
        );
        drop(screen);
        let mut again = Screen::started_again(cx, kept);
        assert_eq!(again.written().as_deref(), Some("xsaved"));
        assert!(!again.is_marked("a.rs"));
    }

    #[gpui::test]
    fn a_save_that_fails_is_tried_again_when_the_host_is_back_again(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        waiting_file(&mut screen);
        screen.documents.hold_writes();
        screen.come_back();
        screen.documents.finish_write(Err(500));
        screen.settle();
        screen.change();
        assert_eq!(screen.documents.writes().len(), 1, "once for each return");
        screen.go_offline();
        screen.change();
        screen.come_back();
        assert_eq!(screen.documents.writes().len(), 2);
    }

    #[gpui::test]
    fn only_what_can_be_kept_is_promised(cx: &mut TestAppContext) {
        const CASES: [fn(&mut Screen<'_>); 2] = [type_on_a_full_disk, open_a_page];
        for open in CASES {
            let mut screen = Screen::with_panel(cx);
            open(&mut screen);
            screen.go_offline();
            screen.save();
            assert_eq!(screen.toasts(), [NO_PROMISE]);
        }
    }
}
