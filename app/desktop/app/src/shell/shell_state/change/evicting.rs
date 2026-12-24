use layout::Command;

use crate::panes::strip::ide::tab::tab_cap;
use crate::shell::shell_state::ShellState;

impl ShellState {
    pub(in crate::shell) fn set_open_limit(
        &mut self,
        setting: Option<f64>,
    ) {
        self.open_limit = tab_cap::limit(setting);
    }

    pub(in crate::shell) fn take_evicted(&mut self) -> Vec<String> {
        std::mem::take(&mut self.evicted)
    }

    pub(in crate::shell::shell_state) fn make_room(
        &mut self,
        commands: Vec<Command>,
    ) -> Vec<Command> {
        let layout = self.history.layout();
        let victims = tab_cap::evictions(layout, &commands, self.open_limit, &self.dirty);
        let names: Vec<String> = victims
            .iter()
            .map(|pane| {
                self.titles
                    .get(pane)
                    .map_or_else(|| pane.to_string(), |t| t.to_string())
            })
            .collect();
        self.evicted.extend(names);
        let closing = victims.into_iter().map(|pane| Command::ClosePane { pane });
        closing.chain(commands).collect()
    }
}

#[cfg(test)]
mod tests {
    use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
    use crate::system::test_support::{open_chat, shell_rig};

    #[test]
    fn what_the_limit_pushed_out_is_told_once() {
        let mut rig = shell_rig();
        rig.shell.set_open_limit(Some(1.0));
        open_chat(&mut rig.shell, "c1");
        for browser in ["b1", "b2", "b3"] {
            rig.shell
                .open_spec(PaneSpec::browser(browser, "c1").unwrap());
        }
        assert!(!rig.shell.take_evicted().is_empty(), "something made room");
        assert!(rig.shell.take_evicted().is_empty(), "once");
    }
}
