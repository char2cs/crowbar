use std::rc::Rc;

use codeview::Thread;
use gpui::{App, AppContext as _, Context};
use pagefeed::Route;
use sheet::Face;
use sidebar::ProjectId;
use stage::Page;
use stageview::{Body, Filling, Header, Title, WebPage, Words};
use store::DraftThread;
use store::extensions::{ThreadSlots, ViewTarget};

use crate::phone::route;
use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::work::page::desk_frame::DeskFrame;
use crate::phone::shown::phone_view::work::page::own::off_page::OffPage;
use crate::phone::shown::phone_view::work::page::standing::Standing;
use crate::phone::shown::phone_view::work::page::words;

pub(crate) const TO_THE_CODE: &str = "open-code";
const FILES_AND_TERMINAL: &str = "Files and terminal";
const CODE: &str = "Code";
const UNNAMED: &str = "Thread";
const UNSENT: &str = "New thread";

impl PhoneView {
    pub(crate) fn show_the_thread(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let slots = self.slots();
        let Some(thread) = self.thread_to_show(slots.as_ref(), cx) else {
            self.follow_places(cx);
            self.show_the_code(None, cx);
            return self.say_why_there_is_no_page(slots.as_ref(), cx);
        };
        let words = self.words_of(&thread, slots.as_ref());
        self.stand_on_the_page((&thread.id, words), None, cx);
        self.show_the_code(Some(&thread), cx);
        let desk = &self.work.desk;
        let is_behind = self.route.page() == Page::Threads && !self.has_rested();
        if !is_behind && desk.read(cx).thread() != Some(&thread) {
            desk.update(cx, |desk, cx| desk.show_thread(thread, cx));
        }
        desk.update(cx, codeview::Workspace::close_withdrawn);
        self.follow_places(cx);
    }

    fn say_why_there_is_no_page(
        &mut self,
        slots: Option<&ThreadSlots>,
        cx: &mut Context<'_, Self>,
    ) {
        let row = self.route.thread();
        let off = row.and_then(|row| Some((self.on_the_desk(row, slots), self.what_is_off(row)?)));
        let Some((row, off)) = off else {
            return self.empty_the_page(cx);
        };
        let words = Words {
            opens: None,
            ..self.words_of(&row, slots)
        };
        self.stand_on_the_page((&row.id, words), Some(&off), cx);
    }

    pub(crate) fn bring_the_pages(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let desk = &self.work.desk;
        desk.update(cx, codeview::Workspace::keep_a_chat_ready);
        self.show_the_thread(cx);
    }

    pub(crate) fn slots(&self) -> Option<ThreadSlots> {
        let thread = self.route.thread_id()?;
        self.ports.pages.slots(thread)
    }

    fn thread_to_show(
        &self,
        slots: Option<&ThreadSlots>,
        cx: &App,
    ) -> Option<Thread> {
        let row = self.route.thread()?;
        let page = match self.page_of_the_row(row, cx) {
            Route::Keep => None,
            Route::View(kind, params) => Some((kind, params)),
            Route::Refuse => return None,
        };
        Some(Thread {
            page,
            ..self.on_the_desk(row, slots)
        })
    }

    pub(crate) fn on_the_desk(
        &self,
        thread: &route::thread::Thread,
        slots: Option<&ThreadSlots>,
    ) -> Thread {
        let space = ProjectId::from(thread.space.as_str());
        let host = self.chosen_host().map_or_default(|host| host.name);
        let place = words::place(slots, &self.name_of(&space));
        Thread {
            id: thread.id.clone(),
            title: self.title_of((&space, &thread.id)),
            route: words::route(&place),
            space: thread.space.clone(),
            host,
            page: None,
        }
    }

    fn title_of(
        &self,
        (space, thread): (&ProjectId, &str),
    ) -> String {
        if DraftThread::is_draft(thread) {
            return UNSENT.to_owned();
        }
        let rows = self.ports.places.tree(space).rows;
        let row = rows.iter().find(|row| row.id.as_str() == thread);
        row.map_or(UNNAMED, |row| row.shown_label()).to_owned()
    }

    fn name_of(
        &self,
        space: &ProjectId,
    ) -> String {
        let spaces = self.ports.places.projects();
        let space = spaces.into_iter().find(|listed| &listed.id == space);
        space.map_or_default(|space| space.name)
    }

    fn words_of(
        &self,
        thread: &Thread,
        slots: Option<&ThreadSlots>,
    ) -> Words {
        if DraftThread::is_draft(&thread.id) {
            return Words::default();
        }
        let space = ProjectId::from(thread.space.as_str());
        let mut chips = slots.into_iter().flat_map(|slots| &slots.chips.0);
        let pressed = chips.find(|chip| chip.item.action.is_some());
        Words {
            name: thread.title.clone().into(),
            place: words::place(slots, &self.name_of(&space)),
            opens: pressed.map(|chip| words::opens(&chip.item).to_owned().into()),
        }
    }

    fn stand_on_the_page(
        &mut self,
        (thread, words): (&str, Words),
        off: Option<&ViewTarget>,
        cx: &mut Context<'_, Self>,
    ) {
        let was = self.work.shown.take();
        let was = was.filter(|was| was.thread == thread && was.off.as_ref() == off);
        let is_same = was.as_ref().is_some_and(|was| was.words == words);
        let body = was.map(|was| was.body);
        let body = body.unwrap_or_else(|| self.fresh_body(off, cx));
        self.work.shown = Some(Standing {
            thread: thread.to_owned(),
            words: words.clone(),
            off: off.cloned(),
            body: body.clone(),
        });
        if is_same {
            return;
        }
        let to_the_code = Face::new((TO_THE_CODE, FILES_AND_TERMINAL), CODE);
        let to_the_code = off.is_none().then_some(to_the_code);
        let filling = Filling {
            header: Some(header(words, to_the_code)),
            body,
            ..Filling::default()
        };
        self.stage
            .update(cx, |stage, cx| stage.fill(Page::Thread, filling, cx));
    }

    fn fresh_body(
        &self,
        off: Option<&ViewTarget>,
        cx: &mut Context<'_, Self>,
    ) -> Body {
        if let Some(off) = off {
            let phone = cx.weak_entity();
            return Body::View(cx.new(|_| OffPage::new(off, phone)).into());
        }
        let frame = Rc::new(DeskFrame(self.work.desk.clone(), Page::Thread));
        Body::Web(cx.new(|_| WebPage::new(frame)))
    }

    fn empty_the_page(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.work.shown.take().is_none() {
            return;
        }
        self.stage.update(cx, |stage, cx| {
            stage.fill(Page::Thread, Filling::default(), cx);
        });
    }
}

fn header(
    words: Words,
    button: Option<Face>,
) -> Header {
    let named = Some(words).filter(|words| !words.name.is_empty());
    let title = named.map_or(Title::Blank, Title::Words);
    Header {
        title,
        buttons: button.into_iter().collect(),
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, begin, open};
    use sidebar::DemoShell;

    const CHIPS: &str = r#"{"kind":"slot.thread-header.chips","items":[{"extensionId":"git","segments":[{"text":"crowbar/round","tone":"neutral"}]},{"extensionId":"git","segments":[{"text":"+34","tone":"positive"},{"text":"-2","tone":"negative"}],"tooltip":"review changes","action":"git.openReview"}]}"#;

    fn at_a_thread(
        cx: &mut TestAppContext,
        width: f32,
    ) -> Opened {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        open(cx, (route, px(width)))
    }

    fn behind_the_list() -> Route {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        route.stand_at(Page::Threads, 0);
        assert_eq!(
            (route.page(), route.thread_id()),
            (Page::Threads, Some("chat"))
        );
        route
    }

    #[gpui::test]
    fn the_first_picture_of_the_list_waits_for_no_web_page(cx: &mut TestAppContext) {
        for (route, pages) in [(Route::default(), 1), (behind_the_list(), 2)] {
            let mut opened = begin(cx, (route, px(402.0)), DemoShell::rich());
            assert!(
                opened.find_part("row inv demo").is_some(),
                "the list stands"
            );
            assert_eq!(opened.web.live(), 0, "nothing else was made for it");
            opened.frame();
            assert_eq!(opened.web.live(), pages, "what comes next is made after it");
        }
    }

    #[gpui::test]
    fn no_web_page_is_made_while_the_list_is_still_read(cx: &mut TestAppContext) {
        let mut opened = begin(cx, (behind_the_list(), px(402.0)), DemoShell::loading());
        opened.frame();
        assert_eq!(opened.web.live(), 0);
        opened.hear_outcome("chat");
        assert!(
            opened.web.live() > 0,
            "a thread that is opened waits for nothing"
        );
    }

    #[gpui::test]
    fn a_thread_that_the_app_opens_with_gets_its_page_at_once(cx: &mut TestAppContext) {
        let mut route = behind_the_list();
        route.open_thread(("inv", "chat"));
        let mut opened = begin(cx, (route, px(402.0)), DemoShell::rich());
        assert_eq!(opened.web.live(), 1);
        opened.load();
        opened.frame();
        assert_eq!(opened.web.live(), 2, "the next one is ready behind it");
    }

    #[gpui::test]
    fn a_thread_takes_the_page_that_is_ready_and_the_next_one_waits(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        assert_eq!((opened.web.live(), opened.web.shown()), (1, None));
        opened.hear_outcome("chat");
        opened.settle();
        let first = opened.web.shown().expect("the thread's page");
        assert!(opened.web.heard("chat"), "{:?}", opened.web.told(first));
        assert_eq!(opened.web.live(), 2, "one page is ready for the next");
        opened.load();
        opened.hear_outcome("other");
        opened.settle();
        assert_ne!(opened.web.shown(), Some(first));
        for thread in ["third", "fourth", "fifth"] {
            opened.load();
            opened.hear_outcome(thread);
            opened.settle();
            assert!(opened.web.heard(thread));
            assert!(opened.web.live() <= 4, "{}", opened.web.live());
        }
    }

    #[gpui::test]
    fn the_header_names_the_thread_and_leads_to_its_changes_and_its_code(cx: &mut TestAppContext) {
        let mut opened = at_a_thread(cx, 402.0);
        let name = opened.part_label("title-thread");
        opened.press("title-thread");
        assert_eq!(opened.standing().0, Page::Thread, "nothing changed yet");
        opened.web.give(CHIPS);
        opened.change();
        let want = format!("{name}, review changes");
        assert_eq!(opened.part_label("title-thread"), want);
        opened.press("title-thread");
        assert_eq!(opened.standing().0, Page::Code);
        opened.press("back-code");
        opened.press("open-code-thread");
        assert_eq!(opened.standing().0, Page::Code);
    }

    #[gpui::test]
    fn a_page_that_ios_ended_shows_its_thread_again(cx: &mut TestAppContext) {
        let mut opened = at_a_thread(cx, 402.0);
        let view = opened.web.shown().expect("the thread's page");
        let told = opened.web.told(view).len();
        opened.web.end();
        opened.settle();
        let rested = opened.rested();
        opened.settle();
        assert_eq!(opened.rested(), rested, "it is not at rest while it loads");
        opened.load();
        let again = opened.web.told(view).split_off(told).concat();
        assert!(again.contains("chat"), "{again}");
        opened.frame();
        assert_eq!(opened.rested(), rested + 1);
    }

    #[gpui::test]
    fn a_thread_that_is_gone_leaves_an_empty_page(cx: &mut TestAppContext) {
        let mut opened = at_a_thread(cx, 834.0);
        opened.web.gone.borrow_mut().push("chat".to_owned());
        opened.remove("chat");
        opened.settle();
        assert_eq!(opened.web.shown(), None);
        assert!(opened.window.debug_bounds("title-thread").is_none());
        assert_eq!(opened.web.live(), 1, "only the page that is kept ready");
    }
}
