use codeview::Thread;
use gpui::App;
use pagefeed::Route;
use sidebar::{ProjectId, RowId};
use stageview::Words;
use store::DraftThread;
use store::extensions::ThreadSlots;

use crate::phone::route;
use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::phone_view::work::page::words;

const UNNAMED: &str = "Thread";
const UNSENT: &str = "New thread";

impl PhoneView {
    pub(crate) fn slots(&self) -> Option<ThreadSlots> {
        let thread = self.route.thread_id()?;
        self.ports.pages.slots(thread)
    }

    pub(super) fn thread_to_show(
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
            empty: self.has_no_turn(&thread.id),
        }
    }

    fn has_no_turn(
        &self,
        thread: &str,
    ) -> Option<bool> {
        self.ports.places.has_no_turn(&RowId::from(thread))
    }

    fn title_of(
        &self,
        (space, thread): (&ProjectId, &str),
    ) -> String {
        if DraftThread::is_draft(thread) {
            return UNSENT.to_owned();
        }
        let kept = self.route.thread().filter(|kept| kept.id == thread);
        let kept = || kept.and_then(|kept| kept.name.clone());
        let name = self.listed_name((space, thread)).or_else(kept);
        name.unwrap_or_else(|| UNNAMED.to_owned())
    }

    pub(crate) fn name_of(
        &self,
        space: &ProjectId,
    ) -> String {
        let kept = self.route.thread();
        let kept = kept.filter(|kept| kept.space == space.as_str());
        let kept = || kept.and_then(|kept| kept.space_name.clone());
        self.listed_space(space).or_else(kept).unwrap_or_default()
    }

    pub(super) fn keep_the_names(&mut self) {
        let Some(thread) = self.route.thread() else {
            return;
        };
        let space = ProjectId::from(thread.space.as_str());
        let name = self.listed_name((&space, &thread.id));
        let names = (name, self.listed_space(&space));
        self.go(|route| route.call_the_thread(names));
    }

    fn listed_name(
        &self,
        (space, thread): (&ProjectId, &str),
    ) -> Option<String> {
        let rows = self.ports.places.tree(space).rows;
        let row = rows.iter().find(|row| row.id.as_str() == thread)?;
        Some(row.shown_label().to_owned())
    }

    fn listed_space(
        &self,
        space: &ProjectId,
    ) -> Option<String> {
        let spaces = self.ports.places.projects();
        let space = spaces.into_iter().find(|listed| &listed.id == space)?;
        Some(space.name)
    }

    pub(super) fn words_of(
        &self,
        thread: &Thread,
        slots: Option<&ThreadSlots>,
    ) -> Words {
        if DraftThread::is_draft(&thread.id) {
            return Words::default();
        }
        let space = ProjectId::from(thread.space.as_str());
        let pressed = slots.and_then(words::pressed);
        Words {
            name: thread.title.clone().into(),
            place: words::place(slots, &self.name_of(&space)),
            opens: pressed.map(|chip| words::opens(&chip.item).to_owned().into()),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use sidebar::DemoShell;
    use stage::Page;

    use super::*;
    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::{Opened, open, open_with};

    const CHIPS: &str = r#"{"kind":"slot.thread-header.chips","items":[{"extensionId":"git","segments":[{"text":"crowbar/round","tone":"neutral"}]},{"extensionId":"git","segments":[{"text":"+34","tone":"positive"},{"text":"-2","tone":"negative"}],"tooltip":"review changes","action":"git.openReview"}]}"#;

    #[gpui::test]
    fn the_header_names_the_thread_and_leads_to_its_changes_and_its_code(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("local");
        route.open_thread(("inv", "chat"));
        let mut opened = open(cx, (route, px(402.0)));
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

    fn named(opened: &mut Opened) -> (String, String, String) {
        let title = opened.part_label("title-thread");
        let mut shown = None;
        opened.at_the_desk(|desk, _| shown = desk.thread().cloned());
        let shown = shown.expect("a thread");
        (title, shown.title, shown.route)
    }

    #[gpui::test]
    fn a_host_that_cannot_be_reached_leaves_the_names_that_were_read(cx: &mut TestAppContext) {
        let mut route = Route::default();
        route.enter_host("devbox");
        route.open_thread(("inv", "chat"));
        let mut opened = open_with(cx, (route, px(402.0)), DemoShell::on_down_host());
        let read = named(&mut opened);
        assert_ne!(read.0, UNNAMED);
        assert_eq!(read.2, "inv");
        let mut again = opened.open_again_with(cx, DemoShell::showing_down_host());
        assert_eq!(named(&mut again), read);
        again.hear_outcome("chat");
        assert_eq!(named(&mut again), read, "opened once more");
        again.hear_outcome("another");
        let another = (UNNAMED.to_owned(), UNNAMED.to_owned(), String::new());
        assert_eq!(named(&mut again), another);
    }
}
