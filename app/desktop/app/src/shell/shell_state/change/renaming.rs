use layout::Command;
use protocol::{PaneId, PaneState};
use serde_json::{Map, Value};

use crate::panes::surface::terminals::session::terminal_ids::NAME_KEY;
use crate::shell::shell_state::ShellState;

impl ShellState {
    pub(crate) fn rename_pane(
        &mut self,
        pane: &PaneId,
        name: &str,
    ) {
        let Some(instance) = self.history.layout().pane(pane) else {
            return;
        };
        let Some(state) = named_state(&instance.state, name) else {
            return;
        };
        self.titles.retain(|titled| titled != pane);
        self.apply(vec![Command::SetPaneState {
            pane: pane.clone(),
            state,
        }]);
        self.terminals.name_into(&self.titles);
    }
}

fn named_state(
    state: &PaneState,
    name: &str,
) -> Option<PaneState> {
    let mut fields: Map<String, Value> = state.as_value().as_object().cloned().unwrap_or_default();
    fields.insert(NAME_KEY.to_owned(), Value::from(name));
    PaneState::new(Value::Object(fields)).ok()
}

#[cfg(test)]
mod tests {
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::system::test_support::shell_rig;

    fn opened_terminal(
        rig: &mut crate::system::test_support::ShellRig,
        directory: Option<&str>,
    ) -> protocol::PaneId {
        crate::system::test_support::open_chat(&mut rig.shell, "c1");
        let spec = PaneSpec::terminal("t1", "c1", directory).unwrap();
        rig.shell.open_spec(spec);
        rig.shell.layout().tabs()[0].pane_ids()[1].clone()
    }

    #[test]
    fn renaming_a_terminal_names_its_tab_and_keeps_its_folder() {
        let mut rig = shell_rig();
        let pane = opened_terminal(&mut rig, Some("/work/src"));
        rig.shell.rename_pane(&pane, "old");
        rig.shell.rename_pane(&pane, "logs");
        let title = rig.shell.titles().get(&pane).map(|t| t.to_string());
        assert_eq!(title.as_deref(), Some("logs"));
        let state = rig.shell.layout().pane(&pane).unwrap().state.clone();
        assert_eq!(state.as_value()["directory"], "/work/src", "folder");
    }

    #[test]
    fn the_name_survives_in_the_saved_layout() {
        let mut rig = shell_rig();
        let pane = opened_terminal(&mut rig, None);
        rig.shell.rename_pane(&pane, "logs");
        let state = rig.shell.layout().pane(&pane).unwrap().state.clone();
        assert_eq!(state.as_value()["title"], "logs");
    }
}
