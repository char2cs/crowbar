use gpui::{ClipboardItem, Context};
use layout::{Command, PaneGroup};
use panehost::{ExtensionEvent, IdeTab};
use protocol::{EventName, ExtensionId, ExtensionStatus, HostId, PaneId, Params, SpaceId};
use stage::Page;
use store::{Origin, Outcome};

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::part::section::Section;
use crate::workspace::part::trouble::Trouble as _;

const NEWS: &str = "telling the pages news";
const EXTENSION: &str = "opening an extension's page";

impl Workspace {
    pub fn hear(
        &mut self,
        outcome: Outcome,
        cx: &mut Context<'_, Self>,
    ) {
        match outcome {
            Outcome::FileChanged { thread, path } => {
                self.editors.disk_changed((&thread, Some(&path)), cx);
            },
            Outcome::CopyText(text) => cx.write_to_clipboard(ClipboardItem::new_string(text)),
            Outcome::FilesSynced { thread } => self.editors.disk_changed((&thread, None), cx),
            Outcome::FileMoved(moved) => self.file_moved(&moved, cx),
            Outcome::OpenIdeTab {
                extension,
                tab,
                params,
            } => {
                let found = self.followed_tab((&extension, &tab), params);
                self.open_here(found, cx);
            },
            Outcome::ShowPanel(panel) => {
                self.show_section(Section::Panel(panel), cx);
                cx.emit(Event::Turn(Page::Files));
            },
            Outcome::AskedFrom { origin, then } => self.hear_from(&origin, *then, cx),
            Outcome::PageAnswered {
                pane,
                request,
                result,
            } => {
                let pane = PaneId::new(pane).map_err(panehost::Error::from);
                let events = pane.and_then(|pane| self.pages.host.answer(&pane, request, result));
                let events = events.or_tell("answering a page").unwrap_or_default();
                self.pages_did(events, cx);
            },
            Outcome::ExtensionEvent { .. } => self.tell_the_news(outcome),
            Outcome::HostBack(host) => self.computer_back(&host, cx),
            _ => {},
        }
    }

    fn computer_back(
        &mut self,
        host: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let host = HostId::new(host).map_err(panehost::Error::from);
        let told = host.and_then(|host| self.pages.host.computer_back(&host));
        told.or_tell("loading the pages of a computer that is back");
        self.sync(cx);
    }

    pub fn show_status(
        &mut self,
        status: &ExtensionStatus,
    ) {
        let everywhere = |_: &PaneId| true;
        self.pages
            .host
            .extension_status(status, &everywhere, self.layout.layout())
            .or_tell("telling the pages about an extension");
    }

    pub fn close_withdrawn(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let mut withdrawn = self.pages.host.withdrawn_tab_closes(self.layout());
        let tabs = self.group().map_or_default(PaneGroup::tabs).to_vec();
        withdrawn
            .retain(|close| matches!(close, Command::ClosePane { pane } if tabs.contains(pane)));
        if !withdrawn.is_empty() {
            self.apply(withdrawn, cx);
        }
    }

    fn hear_from(
        &mut self,
        origin: &Origin,
        then: Outcome,
        cx: &mut Context<'_, Self>,
    ) {
        let shown = self.thread.as_ref().map(|thread| thread.id.as_str());
        let asking = origin.thread.as_deref();
        let Some(asking) = asking.filter(|asking| Some(*asking) != shown) else {
            return self.hear(then, cx);
        };
        match then {
            Outcome::OpenIdeTab {
                extension,
                tab,
                params,
            } => {
                let found = self.followed_tab((&extension, &tab), params);
                self.open_there(asking, found, cx);
            },
            Outcome::ShowPanel(panel) => {
                tracing::info!(?panel, "the thread that asked for it is not shown");
            },
            other => self.hear(other, cx),
        }
    }

    fn open_here(
        &mut self,
        found: Option<(IdeTab, Params)>,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some((tab, extra)) = found {
            self.open_extension_tab(self.shown_pane(), (&tab, extra), cx);
        }
    }

    fn open_there(
        &mut self,
        thread: &str,
        found: Option<(IdeTab, Params)>,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some((from, (tab, extra))) = self.page_of(thread).zip(found) {
            self.open_beside(&from, (&tab, extra), cx);
        }
    }

    fn followed_tab(
        &self,
        (extension, tab): (&str, &str),
        params: Vec<(String, String)>,
    ) -> Option<(IdeTab, Params)> {
        let extension = ExtensionId::new(extension).or_tell(EXTENSION);
        let tab = extension.and_then(|extension| self.pages.host.ide_tab(&extension, tab));
        let mut params = params.into_iter();
        let extra = params.try_fold(Params::default(), |all, (key, value)| all.with(key, value));
        let extra = extra.or_tell(EXTENSION);
        tab.zip(extra)
    }

    fn tell_the_news(
        &self,
        outcome: Outcome,
    ) {
        let Outcome::ExtensionEvent {
            extension,
            space,
            name,
            payload,
            ..
        } = outcome
        else {
            return;
        };
        let extension = ExtensionId::new(extension).or_tell(NEWS);
        let name = EventName::new(name).or_tell(NEWS);
        let Some((extension_id, name)) = extension.zip(name) else {
            return;
        };
        let event = ExtensionEvent {
            extension_id,
            space_id: SpaceId::new(space).or_tell(NEWS),
            name,
            payload,
        };
        let told = self.pages.host.deliver_event(event);
        told.or_tell(NEWS);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::ExtensionPanel;
    use store::{Follower, Origin, Outcome};

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn what_an_action_leads_to_is_shown_here(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        screen.hear(Outcome::ShowPanel(ExtensionPanel::new("git", "changes")));
        assert_eq!(screen.turned(), Some(stage::Page::Files));
        screen.hear(Outcome::OpenIdeTab {
            extension: "git".to_owned(),
            tab: "diff".to_owned(),
            params: vec![("path".to_owned(), "b.rs".to_owned())],
        });
        let shown = screen.shown_pane();
        assert_eq!(screen.param_of(&shown, "path").as_deref(), Some("b.rs"));
    }

    fn asked_from(
        thread: &str,
        then: Outcome,
    ) -> Outcome {
        let origin = Origin {
            window: Follower::MAIN,
            thread: Some(thread.to_owned()),
        };
        let then = Box::new(then);
        Outcome::AskedFrom { origin, then }
    }

    #[gpui::test]
    fn a_late_answer_stays_with_the_thread_that_asked(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        let diff = || Outcome::OpenIdeTab {
            extension: "git".to_owned(),
            tab: "diff".to_owned(),
            params: Vec::new(),
        };
        let panel = Outcome::ShowPanel(ExtensionPanel::new("git", "changes"));
        screen.show_thread("t2");
        screen.hear(asked_from("t1", diff()));
        screen.hear(asked_from("t1", panel));
        screen.hear(asked_from("closed", diff()));
        assert_eq!(screen.tabs(), ["New tab"], "nothing opens in front");
        assert_eq!(screen.turned(), None);
        screen.show_thread("t1");
        assert_ne!(screen.tabs(), ["New tab"], "it waits where it was asked");
        screen.hear(asked_from("t1", diff()));
        assert_eq!(screen.turned(), Some(stage::Page::Code));
    }

    #[gpui::test]
    fn a_panel_opened_while_its_computer_was_away_loads_when_it_is_back(cx: &mut TestAppContext) {
        let mut screen = Screen::with_panel(cx);
        let panel = screen.show_panel();
        let first = screen.view_of(&panel);
        screen.hear(Outcome::HostBack("local".to_owned()));
        let second = screen.view_of(&panel);
        assert!(second.is_some() && second != first);
        screen.say_ready(&panel);
        screen.hear(Outcome::HostBack("local".to_owned()));
        assert_eq!(screen.view_of(&panel), second, "what is there stays");
    }

    #[gpui::test]
    fn the_content_of_a_file_that_was_copied_can_be_pasted(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.hear(Outcome::CopyText("fn main() {}".to_owned()));
        assert_eq!(screen.clipboard().as_deref(), Some("fn main() {}"));
    }
}
