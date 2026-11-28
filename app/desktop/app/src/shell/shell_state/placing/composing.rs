use layout::{Command, PaneInstance, SpaceId};
use panehost::Keyboard;
use protocol::{PaneId, PaneState};
use store::DraftThread;

use crate::error::Result;
use crate::panes::kinds::composer_surface::ComposerSurface;
use crate::panes::kinds::core_panes::{THREAD_ID, chat_type, draft_of, draft_params};
use crate::shell::shell_state::ShellState;

impl ShellState {
    pub(crate) fn compose(
        &mut self,
        draft: &DraftThread,
        surface: Option<ComposerSurface>,
    ) -> Option<PaneId> {
        let instance = match self.composing(draft, surface) {
            Ok(instance) => instance,
            Err(error) => {
                tracing::warn!(%error, "could not compose a new thread");
                return None;
            },
        };
        let pane = instance.pane_id.clone();
        let space = SpaceId::new(&draft.project);
        self.apply(vec![Command::Compose { space, instance }]);
        Some(pane)
    }

    pub(crate) fn give_keyboard_to_pane(&mut self) {
        self.keyboard = Keyboard::Pane;
    }

    pub(crate) fn stage_composer(&self) -> Option<&PaneInstance> {
        if self.showing().is_some() {
            return None;
        }
        self.history.layout().composer(&self.space())
    }

    fn composing(
        &self,
        draft: &DraftThread,
        surface: Option<ComposerSurface>,
    ) -> Result<PaneInstance> {
        let (pane_id, thread) = match self.held_composer(draft) {
            Some(held) => held,
            None => (PaneId::new(self.serials.next_pane())?, draft.id.clone()),
        };
        let draft = DraftThread {
            id: thread,
            ..draft.clone()
        };
        let params = draft_params(&draft)?;
        let params = match surface {
            Some(surface) => surface.tagged(params)?,
            None => params,
        };
        Ok(PaneInstance {
            pane_id,
            type_id: chat_type()?,
            params,
            state: PaneState::default(),
        })
    }

    fn held_composer(
        &self,
        draft: &DraftThread,
    ) -> Option<(PaneId, String)> {
        let mut composers = self.history.layout().composers();
        composers.find_map(|(space, held)| {
            let own = draft_of(&held.params)?;
            let same = space.as_str() == draft.project
                && own.workspace == draft.workspace
                && own.parent == draft.parent;
            same.then(|| (held.pane_id.clone(), own.id))
        })
    }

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
