use layout::Command;
use store::DraftThread;

use crate::panes::kinds::core_panes::THREAD_ID;
use crate::shell::shell_state::ShellState;

impl ShellState {
    pub(crate) fn open_sent_composers(&mut self) {
        let composers = self.history.layout().composers();
        let sent = composers.filter(|(_, composer)| {
            let thread = composer.params.get(THREAD_ID);
            thread.is_some_and(|thread| !DraftThread::is_draft(thread))
        });
        let opening: Vec<Command> = sent
            .map(|(_, composer)| Command::OpenComposed {
                pane: composer.pane_id.clone(),
                tab: self.serials.next_tab(),
            })
            .collect();
        self.run(opening);
    }
}

#[cfg(test)]
mod tests {
    use layout::{PaneInstance, SpaceId};
    use protocol::{PaneId, PaneState};

    use super::*;
    use crate::panes::kinds::core_panes::{chat_params, chat_type};
    use crate::test_support::shell_rig;

    fn compose(
        pane: &str,
        thread: &str,
    ) -> Command {
        let instance = PaneInstance {
            pane_id: PaneId::new(pane).unwrap(),
            type_id: chat_type().unwrap(),
            params: chat_params(thread).unwrap(),
            state: PaneState::default(),
        };
        Command::Compose {
            space: SpaceId::default(),
            instance,
        }
    }

    #[test]
    fn only_a_composer_whose_thread_is_real_leaves_for_a_tab() {
        let mut rig = shell_rig();
        rig.shell
            .apply(vec![compose("n", "draft-1"), compose("m", "c9")]);
        rig.shell.open_sent_composers();
        let layout = rig.shell.layout();
        let composing: Vec<&str> = layout
            .composers()
            .map(|(_, held)| held.pane_id.as_str())
            .collect();
        let tabbed: Vec<PaneId> = layout
            .tabs()
            .iter()
            .flat_map(layout::Tab::pane_ids)
            .collect();
        assert_eq!(composing, ["n"], "the draft stays");
        assert_eq!(tabbed, [PaneId::new("m").unwrap()], "the sent one moved");
    }
}
