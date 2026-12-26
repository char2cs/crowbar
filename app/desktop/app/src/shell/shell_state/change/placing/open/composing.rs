use layout::{Command, PaneInstance, SpaceId};
use protocol::{PaneId, PaneState};
use store::DraftThread;

use crate::error::Result;
use crate::panes::surface::kinds::core::composer_surface::ComposerSurface;
use crate::panes::surface::kinds::core::core_panes::{
    AWAITING, THREAD_ID, awaiting_first_message, chat_type, draft_of, draft_params,
};
use crate::panes::surface::kinds::host::pane_opener::promote_composer;
use crate::shell::shell_state::ShellState;

impl ShellState {
    pub(crate) fn compose(
        &mut self,
        draft: &DraftThread,
    ) -> Option<PaneId> {
        let instance = match self.composing(draft) {
            Ok(instance) => instance,
            Err(error) => {
                tracing::warn!(%error, "could not compose a new thread");
                return None;
            },
        };
        let pane = instance.pane_id.clone();
        let space = SpaceId::new(&draft.space);
        self.apply(vec![Command::Compose { space, instance }]);
        Some(pane)
    }

    pub(crate) fn give_keyboard_to_pane(&mut self) {
        self.keyboard.yield_to_pane();
    }

    fn composing(
        &self,
        draft: &DraftThread,
    ) -> Result<PaneInstance> {
        let (pane_id, thread) = match self.held_composer(draft) {
            Some(held) => held,
            None => (PaneId::new(self.serials.next_pane())?, draft.id.clone()),
        };
        let draft = DraftThread {
            id: thread,
            ..draft.clone()
        };
        let mut params = draft_params(&draft)?;
        if !DraftThread::is_draft(&draft.id) {
            params = awaiting_first_message(params)?;
        }
        let params = ComposerSurface::Modal.tagged(params)?;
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
        let created = !DraftThread::is_draft(&draft.id);
        let mut held = self.composers_at(draft);
        held.find(|(composer, _)| awaits(composer) == created)
            .map(|(composer, own)| (composer.pane_id.clone(), own.id))
    }

    fn composers_at<'a>(
        &'a self,
        place: &'a DraftThread,
    ) -> impl Iterator<Item = (&'a PaneInstance, DraftThread)> {
        let composers = self.history.layout().composers();
        let own_space = composers.filter(|(space, _)| space.as_str() == place.space);
        own_space.filter_map(|(space, held)| {
            let own = draft_of(space.as_str(), &held.params)?;
            let same =
                own.folder == place.folder && own.parent == place.parent && own.mode == place.mode;
            same.then_some((held, own))
        })
    }

    pub(crate) fn open_sent_composers(
        &mut self,
        started: &dyn Fn(&str) -> bool,
    ) -> Vec<String> {
        let layout = self.history.layout();
        let sent = layout.composers().filter_map(|(_, composer)| {
            let thread = composer.params.get(THREAD_ID)?;
            let under_way = !awaits(composer) || started(thread);
            let chat = !DraftThread::is_draft(thread) && under_way;
            chat.then_some((thread, (&composer.type_id, &composer.params)))
        });
        let (made, opening): (Vec<_>, Vec<_>) = sent
            .filter_map(|(thread, chat)| {
                let opening = promote_composer(layout, chat, &self.serials).ok()?;
                Some((thread.to_owned(), opening))
            })
            .unzip();
        self.run(opening.into_iter().flatten().collect());
        made
    }
}

fn awaits(composer: &PaneInstance) -> bool {
    composer.params.get(AWAITING).is_some()
}

#[cfg(test)]
mod tests {
    use layout::{PaneInstance, SpaceId};
    use protocol::{PaneId, PaneState};

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::{
        PICTURE_IN_PICTURE, PLACEMENT, chat_params, chat_type,
    };
    use crate::system::test_support::shell_rig;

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

    fn waiting(
        pane: &str,
        thread: &str,
    ) -> Command {
        let mut command = compose(pane, thread);
        if let Command::Compose { instance, .. } = &mut command {
            instance.params = awaiting_first_message(instance.params.clone()).unwrap();
        }
        command
    }

    #[test]
    fn a_composer_leaves_for_a_tab_once_its_chat_is_under_way() {
        let mut rig = shell_rig();
        rig.shell.apply(vec![
            compose("n", "draft-1"),
            compose("m", "c9"),
            waiting("q", "c1"),
            waiting("r", "c2"),
        ]);
        let made = rig.shell.open_sent_composers(&|chat| chat == "c2");
        assert_eq!(made, ["c9", "c2"], "the threads that left the composer");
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
        assert_eq!(composing, ["n", "q"], "the draft and the unnamed chat stay");
        assert_eq!(tabbed, ["m", "r"].map(|pane| PaneId::new(pane).unwrap()));
        let params = &layout.pane(&tabbed[1]).unwrap().params;
        assert_eq!(*params, chat_params("c2").unwrap(), "an ordinary chat");
        assert!(layout.floating().next().is_none(), "in the main window");
    }

    #[test]
    fn a_composer_sent_to_picture_in_picture_opens_its_chat_in_a_floating_tab() {
        let mut rig = shell_rig();
        let mut sent = compose("q", "c1");
        if let Command::Compose { instance, .. } = &mut sent {
            instance.params = instance
                .params
                .clone()
                .with(PLACEMENT, PICTURE_IN_PICTURE)
                .unwrap();
        }
        rig.shell.apply(vec![sent]);
        rig.shell.open_sent_composers(&|_| true);
        let layout = rig.shell.layout();
        let tab = layout.tabs().first().map(layout::Tab::id).expect("a tab");
        assert_eq!(layout.floating().collect::<Vec<_>>(), [tab], "floating");
        let pane = &layout.tab(tab).unwrap().pane_ids()[0];
        assert_eq!(
            layout.pane(pane).unwrap().params,
            chat_params("c1").unwrap()
        );
    }
}
