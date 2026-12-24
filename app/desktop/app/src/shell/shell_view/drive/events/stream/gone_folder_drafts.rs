use gpui::Context;
use layout::{Command, PaneInstance, SpaceId};
use protocol::Params;
use ui::ToastKind;

use crate::panes::surface::kinds::core::core_panes::draft_of;
use crate::shell::shell_view::ShellView;
use crate::shell::window::notice::notice_key::NoticeKey;

const PLACE: [&str; 2] = ["folderId", "parentThreadId"];
const MOVED: &str = "That folder is gone. The new thread now starts in the space.";

impl ShellView {
    pub(crate) fn move_drafts_out_of_gone_folders(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let composers = self.state.layout().composers();
        let checked: Vec<(bool, Command)> = composers
            .map(|(space, held)| self.outside_gone_folder(space, held))
            .collect();
        if !checked.iter().any(|(moved, _)| *moved) {
            return false;
        }
        self.state
            .apply(checked.into_iter().map(|(_, command)| command).collect());
        self.show_notice(NoticeKey::Command, (ToastKind::Info, MOVED.to_owned()), cx);
        true
    }

    fn outside_gone_folder(
        &self,
        space: &SpaceId,
        held: &PaneInstance,
    ) -> (bool, Command) {
        let draft = draft_of(space.as_str(), &held.params);
        let gone = draft.and_then(|draft| self.data.draft_outside_gone_folder(&draft));
        let kept = gone.as_ref().and_then(|_| without_place(&held.params));
        let moved = kept.is_some();
        let instance = PaneInstance {
            params: kept.unwrap_or_else(|| held.params.clone()),
            ..held.clone()
        };
        let space = space.clone();
        (moved, Command::Compose { space, instance })
    }
}

fn without_place(params: &Params) -> Option<Params> {
    let mut kept = params.iter().filter(|(key, _)| !PLACE.contains(key));
    kept.try_fold(Params::default(), |all, (key, value)| all.with(key, value))
        .ok()
}
