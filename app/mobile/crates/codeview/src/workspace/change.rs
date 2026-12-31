use gpui::Context;
use layout::Command;
use panehost::{PaneSpec, chat_pane, chat_params, chat_type, evictions, open_view_commands};
use protocol::PaneId;
use ui::{Theme, Themes, ToastContent, ToastKind, ToastLifetime};

use crate::look::faces::wear_in_kit;
use crate::workspace::Workspace;
use crate::workspace::part::choices::Choices;
use crate::workspace::part::event::Event;
use crate::workspace::part::thread::Thread;
use crate::workspace::part::trouble::Trouble as _;

const LIMIT: &str = "open-limit";
const REMEMBERED: usize = 10;

impl Workspace {
    pub fn show_thread(
        &mut self,
        thread: Thread,
        cx: &mut Context<'_, Self>,
    ) {
        let kind = chat_type().and_then(|kind| Ok((kind, chat_params(&thread.id)?)));
        let commands = kind
            .and_then(|pane| open_view_commands(self.layout(), &thread.space, pane, &self.serials));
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

    pub fn save(&self) -> layout::Result<Vec<u8>> {
        layout::store(self.layout(), &[])
    }

    pub fn data_changed(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.editors.data_changed(cx);
        self.terminals.data_changed();
        self.save_waiting(cx);
        self.refresh(cx);
    }

    pub fn follow_choices(
        &mut self,
        choices: Choices,
        cx: &mut Context<'_, Self>,
    ) {
        self.choices = choices.wearing(Theme::app(cx));
        self.terminals.apply(self.choices.terminal.clone(), cx);
        cx.notify();
    }

    pub(crate) fn watch_theme(cx: &mut Context<'_, Self>) {
        wear_in_kit(cx);
        cx.observe_global::<Themes>(Self::follow_theme).detach();
    }

    fn follow_theme(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        wear_in_kit(cx);
        if self.choices.terminal.font_family != Theme::app(cx).mono_family() {
            self.follow_choices(self.choices.clone(), cx);
        }
    }

    #[must_use]
    pub fn chat(&self) -> Option<PaneId> {
        chat_pane(self.layout(), &self.thread.as_ref()?.id)
    }

    pub(crate) fn open(
        &mut self,
        spec: protocol::Result<PaneSpec>,
        cx: &mut Context<'_, Self>,
    ) {
        let commands = spec.and_then(|spec| spec.open_beside_host(self.layout(), &self.serials));
        self.apply(commands.or_tell("opening a tab").unwrap_or_default(), cx);
    }

    pub(crate) fn apply(
        &mut self,
        commands: Vec<Command>,
        cx: &mut Context<'_, Self>,
    ) {
        let full = evictions(
            self.layout(),
            &commands,
            self.choices.open_limit,
            &self.dirty,
        );
        self.tell_full(&full, cx);
        let closes = full.into_iter().map(|pane| Command::ClosePane { pane });
        for command in closes.chain(commands).collect::<Vec<_>>() {
            self.remember_closed(&command);
            self.layout.apply(command).or_tell("changing the tabs");
        }
        self.refresh(cx);
        cx.emit(Event::Changed);
    }

    pub(crate) fn refresh(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let layout = self.layout.layout();
        self.ids.follow(layout);
        self.terminals.release();
        self.editors.follow(layout, None);
        self.titles.retain(|pane| layout.pane(pane).is_some());
        self.dirty.retain(|pane| layout.pane(pane).is_some());
        self.terminal_pages
            .retain(|pane, _| layout.pane(pane).is_some());
        self.pages
            .bars
            .retain(|pane, _| layout.pane(pane).is_some());
        self.waiting.retain(|pane| layout.pane(pane).is_some());
        self.closing.retain(|pane| layout.pane(pane).is_some());
        self.ids.name_into(&self.titles);
        self.sync(cx);
        cx.notify();
    }

    fn remember_closed(
        &mut self,
        command: &Command,
    ) {
        let layout = self.layout.layout();
        let closed = layout.closed_by(command);
        let specs = closed.iter().filter_map(|pane| layout.pane(pane));
        self.closed.extend(specs.filter_map(PaneSpec::reopened));
        let excess = self.closed.len().saturating_sub(REMEMBERED);
        self.closed.drain(..excess);
    }

    fn tell_full(
        &self,
        panes: &[PaneId],
        cx: &mut Context<'_, Self>,
    ) {
        let names: Vec<_> = panes.iter().filter_map(|pane| self.name_of(pane)).collect();
        if let Some(text) = ideshell::closed_for_room(&names) {
            let said = ToastContent::new(ToastKind::Info, text);
            self.show_toast(LIMIT, said, cx);
        }
    }

    pub(crate) fn show_toast(
        &self,
        key: &str,
        said: ToastContent,
        cx: &mut Context<'_, Self>,
    ) {
        let toast = (said, ToastLifetime::Auto);
        self.toasts.update(cx, |toasts, cx| {
            toasts.show(key.to_owned(), toast, cx);
        });
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;
    use crate::workspace::part::choices::Choices;

    #[gpui::test]
    fn each_thread_has_its_own_tabs_until_it_is_closed(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.show_thread("t2");
        assert_eq!(screen.tabs(), ["New tab"]);
        screen.show_thread("t1");
        assert_eq!(screen.tabs(), ["a.rs"]);
        screen.close_thread("t1");
        screen.show_thread("t1");
        assert_eq!(screen.tabs(), ["New tab"]);
    }

    #[gpui::test]
    fn the_oldest_tab_leaves_when_the_limit_is_reached(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.choose(Choices {
            open_limit: 2,
            ..Choices::default()
        });
        for name in ["a.rs", "b.rs", "c.rs"] {
            screen.open_file(name);
        }
        assert_eq!(screen.tabs(), ["b.rs", "c.rs"]);
        let said = "Closed a.rs to stay within the open tab limit.";
        assert_eq!(screen.toasts(), [said]);
    }
}
