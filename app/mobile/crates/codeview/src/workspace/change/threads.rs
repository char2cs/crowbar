use gpui::Context;
use layout::{Command, FOLDER_ID, PaneInstance, THREAD_ID};
use panehost::{HostEvent, chat_pane, chat_params, chat_type, host_pane, open_view_commands};
use protocol::{PaneId, PaneTypeId, Params};

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::part::thread::Thread;
use crate::workspace::part::trouble::Trouble as _;

const OPENING: &str = "opening a thread";
const SAID_EMPTY: &str = "empty";

impl Workspace {
    pub fn show_thread(
        &mut self,
        thread: Thread,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(page) = thread.page.clone() {
            return self.stand_on(thread, page, cx);
        }
        let params = self.params_to_show(&thread);
        let page = params.and_then(|params| Ok((chat_type()?, params)));
        if let Some(page) = page.or_tell(OPENING) {
            self.stand_on(thread, page, cx);
        }
    }

    fn params_to_show(
        &self,
        thread: &Thread,
    ) -> panehost::Result<Params> {
        let kept = self.params_of(&thread.id);
        let kept = kept.filter(|kept| thread.empty.is_some() || kept.get(SAID_EMPTY).is_none());
        let params = kept.cloned().map_or_else(|| chat_params(&thread.id), Ok)?;
        match thread.empty {
            Some(empty) => Ok(params.with(SAID_EMPTY, empty.to_string())?),
            None => Ok(params),
        }
    }

    pub fn compose(
        &mut self,
        thread: Thread,
        params: Params,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(kind) = chat_type().or_tell(OPENING) {
            self.stand_on(thread, (kind, params), cx);
        }
    }

    fn stand_on(
        &mut self,
        thread: Thread,
        page: (PaneTypeId, Params),
        cx: &mut Context<'_, Self>,
    ) {
        let held = self.page_of(&thread.id);
        let placed = held.map(|pane| Command::SetPaneParams {
            pane,
            params: page.1.clone(),
        });
        self.apply(placed.into_iter().collect(), cx);
        self.stand_at(thread, page, cx);
    }

    fn stand_at(
        &mut self,
        thread: Thread,
        page: (PaneTypeId, Params),
        cx: &mut Context<'_, Self>,
    ) {
        let commands = open_view_commands(self.layout(), &thread.space, page, &self.serials);
        self.thread = Some(thread);
        self.apply(commands.or_tell(OPENING).unwrap_or_default(), cx);
    }

    pub fn close_threads(
        &mut self,
        gone: &[String],
        cx: &mut Context<'_, Self>,
    ) {
        let open = |thread: &Thread| gone.contains(&thread.id);
        self.thread = self.thread.take().filter(|thread| !open(thread));
        let panes = gone.iter().filter_map(|row| self.page_of(row)).collect();
        let close = Command::ClosePanes { panes };
        self.rescue_drafts(&close, cx);
        self.apply(vec![close], cx);
    }

    fn rescue_drafts(
        &self,
        close: &Command,
        cx: &Context<'_, Self>,
    ) {
        let mut closed = self.layout().closed_by(close);
        closed.retain(|pane| self.dirty.contains(pane));
        let rescued = self.editors.rescue(&closed, cx);
        self.editors
            .let_go(&rescued.into_iter().collect::<Vec<_>>());
    }

    #[must_use]
    pub fn rows(&self) -> Vec<(String, String)> {
        let tabs = self.layout().tabs().iter();
        let pages = tabs.flat_map(|tab| {
            let panes = tab.pane_ids().into_iter();
            panes.filter_map(|pane| Some((tab.space().to_owned(), row_of(tab.pane(&pane)?)?)))
        });
        pages.collect()
    }

    #[must_use]
    pub fn chat(&self) -> Option<PaneId> {
        self.page_of(&self.thread.as_ref()?.id)
    }

    pub(crate) fn page_of(
        &self,
        row: &str,
    ) -> Option<PaneId> {
        let chat = chat_pane(self.layout(), row);
        chat.or_else(|| {
            let folder = Params::default().with(FOLDER_ID, row).ok()?;
            host_pane(self.layout(), &folder)
        })
    }

    #[must_use]
    pub fn params_of(
        &self,
        thread: &str,
    ) -> Option<&Params> {
        let pane = chat_pane(self.layout(), thread)?;
        Some(&self.layout().pane(&pane)?.params)
    }

    pub(crate) fn follow_the_chat(
        &mut self,
        chat: Option<&PaneId>,
        told: &HostEvent,
        cx: &mut Context<'_, Self>,
    ) {
        let HostEvent::ParamsChanged { pane, params } = told else {
            return;
        };
        let named = params.get(THREAD_ID).filter(|_| chat == Some(pane));
        let Some((thread, named)) = self.thread.as_mut().zip(named) else {
            return;
        };
        if thread.id != named {
            named.clone_into(&mut thread.id);
            cx.emit(Event::Became(named.to_owned()));
        }
    }
}

fn row_of(pane: &PaneInstance) -> Option<String> {
    let key = match pane.type_id.as_str() {
        PaneTypeId::CHAT => THREAD_ID,
        PaneTypeId::FOLDER => FOLDER_ID,
        _ => return None,
    };
    pane.params.get(key).map(str::to_owned)
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use panehost::chat_params;

    use crate::test_support::screen::Screen;
    use crate::workspace::part::event::Event;

    #[gpui::test]
    fn a_new_thread_keeps_its_page_when_its_first_message_makes_it_one(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        let mut pages = Vec::new();
        for folder in ["demo", "shop"] {
            let params = chat_params("draft-1").unwrap();
            screen.compose(params.with("folderId", folder).unwrap());
            let kept = screen.params_of("draft-1").unwrap();
            assert_eq!(kept.get("folderId"), Some(folder));
            screen.show_thread("draft-1");
            pages.push((screen.chat(), screen.live_pages()));
        }
        assert_eq!(pages[0], pages[1], "what is typed stays");
        let page = screen.chat();
        screen.say_ready(&page);
        screen.page_says(
            &page,
            r#"{"sdk":1,"kind":"pane.setParams","params":{"threadId":"t9"}}"#,
        );
        assert_eq!(screen.chat(), page);
        assert!(screen.params_of("draft-1").is_none());
        let became = |event: &Event| matches!(event, Event::Became(id) if id == "t9");
        assert_eq!(screen.count(became), 1);
    }

    #[gpui::test]
    fn a_page_hears_whether_its_thread_is_empty_only_while_that_is_known(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        let cases = [
            (Some(true), Some("true")),
            (Some(false), Some("false")),
            (None, None),
        ];
        for (said, told) in cases {
            screen.show_thread_said("t2", said);
            let params = screen.params_of("t2").unwrap();
            assert_eq!(params.get("empty"), told, "{said:?}");
            assert_eq!(params.get("threadId"), Some("t2"));
        }
    }

    #[gpui::test]
    fn unsaved_text_outlives_a_thread_that_was_closed(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.type_into_file("un");
        screen.close_thread("t1");
        screen.show_thread("t1");
        screen.open_path("a.rs");
        assert_eq!(screen.text_of("a.rs"), "unsaved");
    }

    #[gpui::test]
    fn a_thread_and_a_folder_with_a_page_are_known_and_closed_by_their_row(
        cx: &mut TestAppContext
    ) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.show_folder("board");
        assert_eq!(screen.rows(), ["t1", "board"]);
        screen.close_thread("board");
        assert_eq!(screen.rows(), ["t1"]);
        screen.close_thread("t1");
        assert_eq!(screen.saved().pane_count(), 0);
    }
}
