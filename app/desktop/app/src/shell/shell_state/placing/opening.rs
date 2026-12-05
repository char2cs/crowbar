use layout::Command;
use protocol::{PaneId, PaneTypeId, Params};

use super::preview::keeping;
use crate::panes::content::settings_panes::{settings_of, settings_type};
use crate::panes::kinds::core_panes::THREAD_ID;
use crate::panes::kinds::pane_opener::{focus_commands, open_view_commands};
use crate::panes::kinds::pane_spec::PaneSpec;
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
        if self.reopen_chat((&view.0, &view.1)) {
            return;
        }
        let space = self.space_of(&view.1);
        match open_view_commands(self.history.layout(), &space, view, &self.serials) {
            Ok(commands) => apply(self, commands),
            Err(error) => tracing::warn!(%error, "could not open the view"),
        }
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
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::panes::kinds::core_panes::{chat_params, chat_type};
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
    fn a_sidebar_row_hands_the_keyboard_to_a_chat_it_opens_but_not_to_one_already_open() {
        let cases = [("t2", true), ("t1", false)];
        for (chat, page_keys) in cases {
            let mut rig = shell_rig();
            synced_chat(&mut rig);
            rig.shell.keyboard.press();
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
