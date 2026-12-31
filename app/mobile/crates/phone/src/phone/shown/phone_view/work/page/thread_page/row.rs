use codeview::Thread;
use gpui::App;
use pagefeed::Route;
use sidebar::ProjectId;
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

    pub(super) fn words_of(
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
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use stage::Page;

    use crate::phone::route::Route;
    use crate::phone::shown::test_support::opened::open;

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
}
