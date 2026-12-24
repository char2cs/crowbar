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
    pub(crate) fn rearrange_loaded(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let separated = self.separate_per_space();
        let moved = self.move_drafts_out_of_gone_folders(cx);
        let opened = self.open_started_composers(cx);
        let rearranged = opened || separated || moved;
        if rearranged {
            self.refresh(cx);
        }
    }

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
        self.show_note(MOVED.to_owned(), cx);
        true
    }

    pub(crate) fn show_note(
        &mut self,
        text: String,
        cx: &mut Context<'_, Self>,
    ) {
        self.show_notice(NoticeKey::Command, (ToastKind::Info, text), cx);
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

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use store::DraftThread;

    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::test_support::{OTHER, Opened, composer, open_shell};

    #[gpui::test]
    fn a_draft_in_a_removed_folder_moves_to_its_space_and_says_so(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        let draft = DraftThread {
            id: "draft-b".into(),
            space: OTHER.into(),
            folder: "gone".into(),
            parent: "c-parent".into(),
            mode: store::footer::Mode::New,
        };
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_data_outcome(store::Outcome::OpenDraft(draft), window, cx);
        });
        opened.window.run_until_parked();
        let held = |opened: &Opened| composer(opened, OTHER).expect("a draft").1;
        assert_eq!(held(&opened).get("folderId"), Some("gone"), "not yet known");
        let notices = |opened: &Opened| {
            let read = |shell: &ShellView, cx: &gpui::App| shell.notices.read(cx).len();
            shell.read_with(&opened.window, read)
        };
        let before = notices(&opened);
        shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_projects(&[OTHER]);
            shell.move_drafts_out_of_gone_folders(cx);
        });
        opened.window.run_until_parked();
        let moved = held(&opened);
        assert_eq!(
            [moved.get("folderId"), moved.get("parentThreadId")],
            [None, None]
        );
        assert_eq!(moved.get("threadId"), Some("draft-b"), "the same draft");
        assert_eq!(notices(&opened), before + 1, "and says so");
    }
}
