use gpui::Context;
use layout::{Command, THREAD_ID};
use panehost::{HostEvent, chat_pane, chat_params, chat_type, open_view_commands};
use protocol::{PaneId, Params};

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::part::thread::Thread;
use crate::workspace::part::trouble::Trouble as _;

impl Workspace {
    pub fn show_thread(
        &mut self,
        thread: Thread,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(params) = chat_params(&thread.id).or_tell("opening a thread") {
            self.stand_at(thread, params, cx);
        }
    }

    pub fn compose(
        &mut self,
        thread: Thread,
        params: Params,
        cx: &mut Context<'_, Self>,
    ) {
        let held = chat_pane(self.layout(), &thread.id);
        let placed = held.map(|pane| Command::SetPaneParams {
            pane,
            params: params.clone(),
        });
        self.apply(placed.into_iter().collect(), cx);
        self.stand_at(thread, params, cx);
    }

    fn stand_at(
        &mut self,
        thread: Thread,
        params: Params,
        cx: &mut Context<'_, Self>,
    ) {
        let params = self.params_of(&thread.id).cloned().unwrap_or(params);
        let commands = chat_type().and_then(|kind| {
            open_view_commands(self.layout(), &thread.space, (kind, params), &self.serials)
        });
        self.thread = Some(thread);
        self.apply(commands.or_tell("opening a thread").unwrap_or_default(), cx);
    }

    pub fn close_threads(
        &mut self,
        gone: &[String],
        cx: &mut Context<'_, Self>,
    ) {
        let open = |thread: &Thread| gone.contains(&thread.id);
        self.thread = self.thread.take().filter(|thread| !open(thread));
        let panes = panehost::panes_showing(self.layout(), gone);
        self.apply(vec![Command::ClosePanes { panes }], cx);
    }

    #[must_use]
    pub fn chat(&self) -> Option<PaneId> {
        chat_pane(self.layout(), &self.thread.as_ref()?.id)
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
}
