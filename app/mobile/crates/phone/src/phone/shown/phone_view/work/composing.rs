use gpui::{App, Context, Window};
use pagefeed::{chosen_params, draft_of};
use protocol::{PaneId, ShellFrame};
use store::DraftThread;
use store::footer::{Contributor, relay};

use crate::phone::route::row_kind::RowKind;
use crate::phone::route::thread::Thread;
use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::work::feeding::send_all;

const MOVED: &str = "That folder is gone. The new thread now starts in the space.";

impl PhoneView {
    pub(crate) fn compose(
        &mut self,
        draft: DraftThread,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let draft = self.ports.composing.settled(draft);
        if DraftThread::is_draft(&draft.id) {
            self.place_the_draft(&draft, cx);
        }
        self.open_thread((&draft.space, &draft.id), window, cx);
    }

    fn place_the_draft(
        &self,
        draft: &DraftThread,
        cx: &mut Context<'_, Self>,
    ) {
        let params = match chosen_params(draft) {
            Ok(params) => params,
            Err(error) => return self.ports.fail(&error.to_string()),
        };
        let thread = Thread::at((&draft.space, &draft.id), RowKind::Thread);
        let thread = self.on_the_desk(&thread, None);
        self.work
            .desk
            .update(cx, |desk, cx| desk.compose(thread, params, cx));
    }

    pub(crate) fn is_composed(
        &self,
        thread: &str,
        cx: &App,
    ) -> bool {
        DraftThread::is_draft(thread) && self.work.desk.read(cx).params_of(thread).is_some()
    }

    pub(crate) fn keep_the_draft_in_place(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        let draft = self.draft(cx);
        let outside = draft.and_then(|draft| self.ports.composing.outside_a_gone_folder(&draft));
        if let Some(draft) = outside {
            self.place_the_draft(&draft, cx);
            self.show_note(MOVED.to_owned(), cx);
        }
    }

    pub(super) fn follow_places(
        &self,
        cx: &App,
    ) {
        let chat = self.work.desk.read(cx).chat();
        let wanted = chat.zip(self.draft(cx));
        let wanted = wanted.as_ref();
        self.ports
            .composing
            .follow_places(wanted.map(|(chat, draft)| (chat.as_str(), draft)));
    }

    fn draft(
        &self,
        cx: &App,
    ) -> Option<DraftThread> {
        let thread = self.route.thread()?;
        let params = self.work.desk.read(cx).params_of(&thread.id)?;
        draft_of(&thread.space, params).filter(|draft| DraftThread::is_draft(&draft.id))
    }

    pub(crate) fn offer_places(
        &self,
        (pane, space): (&str, &str),
        contributors: &[Contributor],
        cx: &mut App,
    ) {
        let name_of = |extension: &str| self.ports.composing.extension_name(space, extension);
        let (items, state) = relay(contributors, name_of);
        let frames = [
            ShellFrame::NewThreadFooter { items },
            ShellFrame::NewThreadFooterState(state),
        ];
        self.work.desk.update(cx, |desk, _| {
            desk.tell_pages(|pages| send_all(pages, &PaneId::new(pane)?, &frames));
        });
    }

    pub(super) fn follow_the_first_message(
        &mut self,
        id: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(thread) = self.route.thread().cloned() else {
            return;
        };
        self.awaited = Some(id.to_owned());
        self.go(|route| route.open_thread((&thread.space, id)));
        self.keep_the_place(cx);
        self.show_the_thread(cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use stage::Page;
    use store::Outcome;
    use store::footer::{ContributorState, Mode};

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open};

    const ASKED: &str = r#""asked":""#;

    fn draft(folder: &str) -> DraftThread {
        DraftThread {
            id: "draft-1".to_owned(),
            space: "inv".to_owned(),
            folder: folder.to_owned(),
            parent: String::new(),
            mode: Mode::New,
        }
    }

    fn composing(cx: &mut TestAppContext) -> Opened {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.send(Outcome::OpenDraft(draft("demo")));
        opened.settle();
        opened
    }

    #[gpui::test]
    fn a_new_thread_is_an_empty_page_that_knows_where_it_starts(cx: &mut TestAppContext) {
        let mut opened = composing(cx);
        assert_eq!(opened.standing().0, Page::Thread);
        assert!(opened.window.debug_bounds("title-thread").is_none());
        for said in [r#""threadId":"draft-1""#, r#""folderId":"demo""#] {
            assert!(opened.web.heard(said), "{said}");
        }
        let (pane, asked) = opened.web.asked_for.borrow().clone().expect("the places");
        assert_eq!(asked, draft("demo"));
        let git = Contributor {
            extension: "git".to_owned(),
            state: ContributorState::Waiting,
        };
        opened.send(Outcome::Footer {
            pane,
            space: "inv".to_owned(),
            contributors: vec![git],
        });
        assert!(opened.web.heard(r#""waiting":["git"]"#));
        opened.page_says(r#"{"sdk":1,"kind":"slot.new-thread.footer.retry"}"#);
        assert_eq!(opened.web.asked_again.get(), 1);
    }

    #[gpui::test]
    fn an_import_that_is_chosen_again_says_so_to_its_page(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        let importing = DraftThread {
            mode: Mode::Import,
            ..draft("demo")
        };
        let heard = [(); 3].map(|()| {
            opened.send(Outcome::OpenDraft(importing.clone()));
            opened.settle();
            let page = opened.web.shown().expect("a page");
            let told = opened.web.told(page);
            let last = told
                .iter()
                .rev()
                .find_map(|script| script.split_once(ASKED));
            let wish = last.and_then(|(_, rest)| rest.split_once('"'));
            opened.page_says(r#"{"sdk":1,"kind":"command.run","command":"newThread.dismiss"}"#);
            opened.settle();
            (page, wish.expect("a wish").0.to_owned())
        });
        let [first, second, third] = &heard;
        assert!(heard.iter().all(|(page, _)| *page == first.0), "one draft");
        assert!(first.1 != second.1 && second.1 != third.1, "{heard:?}");
    }

    #[gpui::test]
    fn another_place_picked_on_the_page_is_asked_about(cx: &mut TestAppContext) {
        let mut opened = composing(cx);
        let moved = r#"{"sdk":1,"kind":"pane.setParams","params":{"threadId":"draft-1","folderId":"shop","spaceId":"inv"}}"#;
        opened.page_says(moved);
        let asked = opened.web.asked_for.borrow().clone().expect("the places");
        assert_eq!(asked.1, draft("shop"));
    }

    #[gpui::test]
    fn the_first_message_makes_it_a_thread_on_the_same_page(cx: &mut TestAppContext) {
        let mut opened = composing(cx);
        let page = opened.web.shown();
        opened.page_says(r#"{"sdk":1,"kind":"pane.setParams","params":{"threadId":"t77"}}"#);
        opened.change();
        assert_eq!(opened.route().thread_id(), Some("t77"), "it is on its way");
        assert_eq!(opened.web.shown(), page);
        assert_eq!(opened.part_label("title-thread"), "Thread");
        assert_eq!(*opened.web.asked_for.borrow(), None);
        opened.send(Outcome::OpenDraft(draft("demo")));
        opened.settle();
        assert_ne!(opened.web.shown(), page, "the next one starts empty");
    }

    #[gpui::test]
    fn a_new_thread_leaves_a_folder_that_is_gone(cx: &mut TestAppContext) {
        let mut opened = composing(cx);
        opened.web.gone_folders.borrow_mut().push("demo".to_owned());
        opened.change();
        let asked = opened.web.asked_for.borrow().clone().expect("the places");
        assert_eq!(asked.1, draft(""));
        let told = r#""params":{"mode":"new","spaceId":"inv","threadId":"draft-1"}"#;
        assert!(opened.web.heard(told), "the page is told where it is now");
        let held = r#""kind":"chats.held","chats":["draft-1"]"#;
        assert!(opened.web.heard(held), "and that the draft is kept");
        let view = opened.ear.view.clone();
        let toasts = view.read_with(&opened.window, |view, _| view.toasts.clone());
        let said = toasts.read_with(&opened.window, |toasts, _| toasts.shown());
        assert_eq!(said.len(), 1);
        assert_eq!(said[0].1, MOVED);
    }

    #[gpui::test]
    fn one_that_is_given_up_leads_back_to_the_list(cx: &mut TestAppContext) {
        let mut opened = composing(cx);
        opened.page_says(r#"{"sdk":1,"kind":"command.run","command":"newThread.dismiss"}"#);
        opened.settle();
        assert_eq!(opened.standing().0, Page::Threads);
    }
}
