mod keeping;
mod memory;
mod threads;

use gpui::Context;
use layout::Command;
use panehost::{PaneSpec, evictions};

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::part::trouble::Trouble as _;

impl Workspace {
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
        let commands: Vec<_> = closes.chain(commands).collect();
        self.change_tabs(|this| this.carry_out(commands), cx);
        self.refresh(cx);
        cx.emit(Event::Shown);
    }

    fn carry_out(
        &mut self,
        commands: Vec<Command>,
    ) {
        for command in commands {
            self.remember_closed(&command);
            self.layout.apply(command).or_tell("changing the tabs");
        }
    }

    pub(crate) fn refresh(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let layout = self.layout.layout();
        self.ids.follow(layout);
        self.terminals.release();
        self.editors.follow(layout, None);
        self.show_kept_words();
        self.titles.retain(|pane| layout.pane(pane).is_some());
        self.dirty.retain(|pane| layout.pane(pane).is_some());
        self.pages
            .docks
            .retain(|pane, _| layout.pane(pane).is_some());
        self.pages
            .bars
            .retain(|pane, _| layout.pane(pane).is_some());
        self.closing.retain(|pane| layout.pane(pane).is_some());
        self.ids.name_into(&self.titles);
        self.drop_closed_terminals(cx);
        self.sync(cx);
        cx.notify();
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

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
}
