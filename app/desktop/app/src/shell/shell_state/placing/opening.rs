use layout::{Command, Layout, Placement, TabId};
use protocol::{PaneId, PaneTypeId, Params};

use super::preview::keeping;
use crate::error::Result;
use crate::panes::content::settings_panes::{settings_of, settings_type};
use crate::panes::kinds::core_panes::{THREAD_ID, chat_params, chat_type};
use crate::panes::kinds::pane_opener::{
    focus_commands, open_at, open_view_commands, promote_composer,
};
use crate::panes::kinds::pane_spec::PaneSpec;
use crate::panes::tracking::focused_chat::chat_pane;
use crate::shell::shell_state::ShellState;

impl ShellState {
    pub(crate) fn open_view(
        &mut self,
        type_id: PaneTypeId,
        params: Params,
    ) {
        self.open_with((type_id, params), Self::apply);
    }

    pub(crate) fn open_settings(&mut self) -> Option<PaneId> {
        let space = self.space.active();
        let layout = self.history.layout();
        match settings_of(layout, &space) {
            Some(pane) => self.apply(focus_commands(layout, &pane)),
            None => match settings_type() {
                Ok(type_id) => self.open_view(type_id, Params::default()),
                Err(error) => tracing::warn!(%error, "could not open settings"),
            },
        }
        settings_of(self.history.layout(), &space)
    }

    pub(crate) fn open_from_sidebar(
        &mut self,
        view: (PaneTypeId, Params),
    ) {
        let apply: fn(&mut Self, Vec<Command>) =
            match self.history.layout().find_pane(&view.0, &view.1) {
                Some(_) => Self::apply_from_strip,
                None => Self::apply,
            };
        self.open_with(view, apply);
    }

    pub(super) fn space_of(
        &self,
        params: &Params,
    ) -> String {
        let own = self.space_of_chat(params);
        own.unwrap_or_else(|| self.space.active())
    }

    pub(crate) fn space_of_chat(
        &self,
        params: &Params,
    ) -> Option<String> {
        self.space.of_chat(params.get(THREAD_ID)?)
    }

    fn open_with(
        &mut self,
        view: (PaneTypeId, Params),
        apply: fn(&mut Self, Vec<Command>),
    ) {
        let space = self.space_of(&view.1);
        match open_view_commands(self.history.layout(), &space, view, &self.serials) {
            Ok(commands) => apply(self, commands),
            Err(error) => tracing::warn!(%error, "could not open the view"),
        }
    }

    pub(crate) fn open_chat_at(
        &mut self,
        chat: &str,
        (tab, placement): (TabId, Placement),
    ) {
        match self.drop_commands(chat, (tab, placement)) {
            Ok(commands) => self.apply(commands),
            Err(error) => tracing::warn!(%error, "could not open the dropped chat"),
        }
    }

    fn drop_commands(
        &self,
        chat: &str,
        at: (TabId, Placement),
    ) -> Result<Vec<Command>> {
        let (type_id, params) = (chat_type()?, chat_params(chat)?);
        let layout = self.history.layout();
        let mut commands = promote_composer(layout, (&type_id, &params), &self.serials)?;
        commands.push(open_at((type_id, params), at, &self.serials)?);
        Ok(commands)
    }

    pub(crate) fn open_chat_between(
        &mut self,
        chat: &str,
        (listed, gap): (&[TabId], usize),
    ) -> Option<TabId> {
        let to_index = index_at_gap(self.history.layout(), (listed, gap));
        let commands = match self.tab_commands(chat, to_index) {
            Ok(commands) => commands,
            Err(error) => {
                tracing::warn!(%error, "could not open the dropped chat");
                return None;
            },
        };
        let tab = commands.iter().find_map(made_tab);
        self.apply(commands);
        tab
    }

    fn tab_commands(
        &self,
        chat: &str,
        to_index: usize,
    ) -> Result<Vec<Command>> {
        let view = (chat_type()?, chat_params(chat)?);
        let space = self.space_of(&view.1);
        let layout = self.history.layout();
        let mut commands = open_view_commands(layout, &space, view, &self.serials)?;
        let made = commands.iter().find_map(made_tab);
        commands.extend(made.map(|tab| Command::MoveTab { tab, to_index }));
        Ok(commands)
    }

    pub(crate) fn open_spec(
        &mut self,
        spec: PaneSpec,
    ) {
        match self.spec_commands(spec) {
            Ok(commands) => self.apply(keeping(self.history.layout(), commands)),
            Err(error) => tracing::warn!(%error, "could not open the pane"),
        }
    }

    pub(crate) fn reopen_closed(&mut self) -> bool {
        let layout = self.history.layout();
        let hosted = |spec: &PaneSpec| {
            let chat = spec.params.get(THREAD_ID);
            chat.and_then(|chat| chat_pane(layout, chat)).is_some()
        };
        let Some(spec) = self.closed.take_newest(hosted) else {
            return false;
        };
        self.open_spec(spec);
        true
    }
}

fn index_at_gap(
    layout: &Layout,
    (listed, gap): (&[TabId], usize),
) -> usize {
    let position = |id: &TabId| layout.tabs().iter().position(|tab| tab.id() == *id);
    let before = listed.get(gap).and_then(position);
    let after_last = || listed.last().and_then(position).map(|last| last + 1);
    before.or_else(after_last).unwrap_or(layout.tabs().len())
}

fn made_tab(command: &Command) -> Option<TabId> {
    match command {
        Command::AddTab { id, .. } => Some(*id),
        Command::OpenComposed { tab, .. } => Some(*tab),
        _ => None,
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{open_chat, resync, shell_rig, synced_chat};
    use layout::Tab;
    use protocol::{PaneFrame, encode};
    use webview::Call;

    use panehost::IpcMessage;

    fn terminal_titles(rig: &crate::test_support::ShellRig) -> Vec<Option<String>> {
        let panes = rig.shell.layout().tabs()[0].pane_ids();
        let titles = panes
            .iter()
            .skip(1)
            .map(|pane| rig.shell.titles().get(pane));
        titles.map(|title| title.map(|t| t.to_string())).collect()
    }

    #[test]
    fn a_terminal_opened_from_a_folder_is_titled_by_it() {
        let cases = [("/work/src", "src"), ("/work/api", "api")];
        for (folder, expected) in cases {
            let mut rig = shell_rig();
            open_chat(&mut rig.shell, "c1");
            let spec = PaneSpec::terminal("t1", "c1", Some(folder)).unwrap();
            rig.shell.open_spec(spec);
            assert_eq!(
                terminal_titles(&rig),
                [Some(expected.to_owned())],
                "{folder}"
            );
        }
    }

    #[test]
    fn a_terminal_opened_without_a_folder_is_numbered_after_the_open_terminals() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "c1");
        for id in ["t1", "t2"] {
            rig.shell
                .open_spec(PaneSpec::terminal(id, "c1", None).unwrap());
        }
        let expected = ["Terminal 1", "Terminal 2"].map(|name| Some(name.to_owned()));
        assert_eq!(terminal_titles(&rig), expected);
    }

    #[test]
    fn an_opened_chat_gets_its_own_view_and_an_open_one_is_revealed() {
        let mut rig = shell_rig();
        let open = |rig: &mut crate::test_support::ShellRig, chat: &str| {
            rig.shell
                .open_view(chat_type().unwrap(), chat_params(chat).unwrap());
        };
        open(&mut rig, "t1");
        open(&mut rig, "t2");
        assert_eq!(rig.shell.layout().tabs().len(), 2, "a view per chat");
        assert_eq!(rig.shell.layout().pane_count(), 2);
        open(&mut rig, "t1");
        assert_eq!(
            rig.shell.layout().tabs().len(),
            2,
            "t1 revealed, not copied"
        );
        let active = rig.shell.showing().map(Tab::id);
        assert_eq!(active, Some(rig.shell.layout().tabs()[0].id()));
    }

    #[test]
    fn a_chat_dropped_on_a_pane_opens_beside_it_and_an_open_one_moves() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        open_chat(&mut rig.shell, "t2");
        let first = rig.shell.layout().tabs()[0].pane_ids()[0].clone();
        let tab = rig.shell.layout().tabs()[0].id();
        let placement = Placement {
            target: first,
            edge: layout::Edge::Left,
        };
        rig.shell.open_chat_at("t3", (tab, placement.clone()));
        assert_eq!(rig.shell.layout().pane_count(), 3, "t3 opened");
        rig.shell.open_chat_at("t2", (tab, placement.clone()));
        assert_eq!(rig.shell.layout().pane_count(), 3, "t2 moved, not copied");
        let composing = compose_chat(&mut rig.shell, "t4");
        let tabs = rig.shell.layout().tabs().len();
        rig.shell.open_chat_at("t4", (tab, placement));
        let layout = rig.shell.layout();
        let held = layout.tab_of(&composing).map(Tab::id);
        assert_eq!(held, Some(tab), "the composer's own pane moved there");
        assert_eq!((layout.pane_count(), layout.tabs().len()), (4, tabs));
    }

    fn compose_chat(
        shell: &mut ShellState,
        chat: &str,
    ) -> PaneId {
        let pane = PaneId::new("composing").unwrap();
        let instance = layout::PaneInstance {
            pane_id: pane.clone(),
            type_id: chat_type().unwrap(),
            params: chat_params(chat).unwrap(),
            state: protocol::PaneState::default(),
        };
        let space = layout::SpaceId::default();
        shell.apply(vec![Command::Compose { space, instance }]);
        pane
    }

    #[test]
    fn a_closed_file_tab_comes_back_once_and_a_closed_chat_never_does() {
        let mut rig = shell_rig();
        assert!(!rig.shell.reopen_closed(), "nothing closed yet");
        open_chat(&mut rig.shell, "t1");
        let chat = rig.shell.layout().tabs()[0].pane_ids()[0].clone();
        rig.shell
            .open_spec(PaneSpec::editor("t1", "src/a.ts").unwrap());
        let file = rig.shell.layout().tabs()[0].pane_ids()[1].clone();
        rig.shell.apply(vec![Command::ClosePane { pane: file }]);
        rig.shell.apply(vec![Command::ClosePane { pane: chat }]);
        assert!(!rig.shell.reopen_closed(), "nowhere to put the file");
        open_chat(&mut rig.shell, "t1");
        assert!(rig.shell.reopen_closed(), "the file is reopened");
        assert!(!rig.shell.reopen_closed(), "only once, and not the chat");
        assert_eq!(rig.shell.layout().pane_count(), 2, "the chat and its file");
    }

    #[test]
    fn reopening_skips_a_tab_whose_chat_is_not_open() {
        let mut rig = shell_rig();
        let editors = ["t1", "t2"].map(|chat| {
            open_chat(&mut rig.shell, chat);
            let spec = PaneSpec::editor(chat, "src/a.ts").unwrap();
            rig.shell.open_spec(spec.clone());
            spec
        });
        let held = |rig: &crate::test_support::ShellRig, spec: &PaneSpec| {
            let found = rig.shell.layout().find_pane(&spec.type_id, &spec.params);
            found.map(|pane| pane.pane_id.clone())
        };
        for spec in &editors {
            let pane = held(&rig, spec).unwrap();
            rig.shell.apply(vec![Command::ClosePane { pane }]);
        }
        let chat = (chat_type().unwrap(), chat_params("t2").unwrap());
        let chat = rig.shell.layout().find_pane(&chat.0, &chat.1);
        let pane = chat.unwrap().pane_id.clone();
        rig.shell.apply(vec![Command::ClosePane { pane }]);
        assert!(rig.shell.reopen_closed(), "the older file has its chat");
        assert!(held(&rig, &editors[0]).is_some(), "t1's file is back");
        assert!(!rig.shell.reopen_closed(), "t2 is not open");
        open_chat(&mut rig.shell, "t2");
        assert!(rig.shell.reopen_closed(), "still remembered");
        assert!(held(&rig, &editors[1]).is_some(), "t2's file is back");
    }

    #[test]
    fn a_sidebar_row_hands_the_keyboard_to_a_chat_it_opens_but_not_to_one_already_open() {
        let cases = [("t2", true), ("t1", false)];
        for (chat, page_keys) in cases {
            let mut rig = shell_rig();
            synced_chat(&mut rig);
            rig.shell.keep_keyboard_in_shell();
            let row = (chat_type().unwrap(), chat_params(chat).unwrap());
            rig.shell.open_from_sidebar(row);
            resync(&mut rig);
            let pane = rig.shell.showing().and_then(Tab::focused).cloned().unwrap();
            let took = page_took_keys(&mut rig, pane);
            assert_eq!(took, page_keys, "{chat}");
        }
    }

    fn page_took_keys(
        rig: &mut crate::test_support::ShellRig,
        pane: PaneId,
    ) -> bool {
        let register = PaneFrame::Register {
            type_id: chat_type().unwrap(),
            sdk: protocol::SDK_VERSION,
        };
        let text = encode(&register).unwrap();
        rig.shell.handle_ipc(IpcMessage { pane, text });
        let before = rig.mock.calls().len();
        rig.shell.apply_keyboard();
        let calls = rig.mock.calls();
        calls[before..]
            .iter()
            .any(|call| matches!(call, Call::Focus { .. }))
    }
}
