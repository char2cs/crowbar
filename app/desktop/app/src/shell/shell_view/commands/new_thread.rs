use gpui::Context;
use panehost::VisiblePane;
use sidebar::{Command, ProjectId, Sink as _};
use store::DraftThread;
use ui::{Theme, ToastKind};

use crate::panes::content::holes::{visible_composer, visible_panes};
use crate::panes::kinds::composer_surface::ComposerSurface;
use crate::panes::kinds::core_panes::draft_of;
use crate::shell::dialogs::new_thread_modal::visible_card;
use crate::shell::shell_view::ShellView;
use crate::shell::window::notice_key::NoticeKey;

impl ShellView {
    pub(crate) fn new_thread(
        &mut self,
        project: &ProjectId,
        cx: &mut Context<'_, Self>,
    ) {
        let composes = self.data.drafts_new_threads();
        let draft = composes.then(|| self.data.home_draft(project)).flatten();
        if let Some(draft) = draft {
            return self.open_new_thread(&draft, cx);
        }
        let create = Command::NewThread(project.clone());
        if let Err(error) = self.data.commands().dispatch(create) {
            let notice = (ToastKind::Error, error.to_string());
            self.show_notice(NoticeKey::Command, notice, cx);
        }
    }

    pub(crate) fn open_new_thread(
        &mut self,
        draft: &DraftThread,
        cx: &mut Context<'_, Self>,
    ) {
        if self.state.layout().showing(&draft.project).is_none() {
            return self.compose_in_pane(draft, cx);
        }
        self.show_new_thread_modal(draft, cx);
    }

    pub(crate) fn welcome_composer(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let space = ProjectId::from(self.state.space().as_str());
        let Some(draft) = self.data.home_draft(&space) else {
            return;
        };
        self.state.compose(&draft, Some(ComposerSurface::Welcome));
        self.refresh(cx);
    }

    pub(crate) fn seat_composer(&mut self) -> Option<protocol::PaneId> {
        if self.first_run.is_none() && self.state.showing().is_none() {
            self.compose_for_empty_stage();
        }
        let seated = self.state.stage_composer();
        seated.map(|composer| composer.pane_id.clone())
    }

    pub(crate) fn shown_panes(
        &self,
        area: webview::Bounds,
        cx: &Context<'_, Self>,
    ) -> Vec<VisiblePane> {
        let (chrome, _) = self.chrome(cx);
        let framing = (chrome, Theme::of(cx).appearance());
        let source = self.source.as_ref();
        let mut shown = visible_panes(self.state.showing(), area, framing, source);
        let composer = self.state.stage_composer();
        shown.extend(composer.map(|held| visible_composer(held.pane_id.clone(), area, chrome)));
        let card = self.new_thread_pane(cx).cloned();
        shown.extend(card.map(|pane| visible_card(pane, self.pane_area.viewport)));
        shown
    }

    fn compose_in_pane(
        &mut self,
        draft: &DraftThread,
        cx: &mut Context<'_, Self>,
    ) {
        self.state.compose(draft, None);
        self.refresh(cx);
    }

    fn compose_for_empty_stage(&mut self) {
        let space = self.state.space();
        let draft = match self.state.layout().composer(&space) {
            Some(held) if ComposerSurface::of(&held.params) != Some(ComposerSurface::Modal) => None,
            Some(held) => draft_of(&held.params),
            None => self.data.home_draft(&ProjectId::from(space.as_str())),
        };
        if let Some(draft) = draft {
            self.state.compose(&draft, None);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{AppContext as _, TestAppContext};
    use protocol::Params;

    use super::*;
    use crate::shell::shell_view::events::first_run::landing::Landing;
    use crate::shell::shell_view::test_support::{
        OTHER, composer, empty_space, listed, register, shown_and_focused, tabs_of,
    };
    use crate::shell::shell_view::tests::SPACE;

    fn surface(params: &Params) -> Option<&str> {
        params.get("surface")
    }

    #[gpui::test]
    fn a_space_with_no_tabs_shows_the_home_composer_with_the_keyboard(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        let (pane, params) = composer(&opened, OTHER).expect("a composer");
        let thread = params.get("threadId").unwrap();
        assert!(thread.starts_with("draft-"), "{thread}");
        assert_eq!(params.get("workspaceId"), Some("p2-home"));
        assert_eq!(surface(&params), None);
        register(&mut opened, &pane);
        assert_eq!(shown_and_focused(&mut opened, &pane), (true, true));
    }

    #[gpui::test]
    fn closing_the_last_tab_brings_the_composer_back_without_a_surface(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        let shell = opened.shell.clone();
        let held = shell.update(&mut opened.window, |shell, cx| {
            let draft = shell.data.home_draft(&::sidebar::ProjectId::from(SPACE));
            let pane = shell
                .state
                .compose(&draft.unwrap(), Some(ComposerSurface::Modal));
            shell.refresh(cx);
            pane.unwrap()
        });
        let (_, in_modal) = composer(&opened, SPACE).unwrap();
        assert_eq!(surface(&in_modal), Some("modal"), "a tab is shown");
        shell.update(&mut opened.window, |shell, cx| {
            let tab = shell.state.showing().map(layout::Tab::id).unwrap();
            shell.apply_from_strip(&[layout::Command::CloseTab { tab }], cx);
        });
        opened.window.run_until_parked();
        assert_eq!(tabs_of(&opened, SPACE), 0);
        let (pane, params) = composer(&opened, SPACE).unwrap();
        assert_eq!((pane, surface(&params)), (held, None));
        assert_eq!(params.get("threadId"), in_modal.get("threadId"));
    }

    #[gpui::test]
    fn sidebar_new_thread_with_no_tabs_focuses_the_composer(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        let (pane, _) = composer(&opened, OTHER).unwrap();
        register(&mut opened, &pane);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.state.keep_keyboard_in_shell();
            shell.refresh(cx);
        });
        assert!(!shown_and_focused(&mut opened, &pane).1, "the shell's");
        let new = ::sidebar::Command::NewThread(::sidebar::ProjectId::from(OTHER));
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_sidebar_command(&new, window, cx);
        });
        opened.window.run_until_parked();
        assert_eq!(
            composer(&opened, OTHER).map(|(held, _)| held),
            Some(pane.clone())
        );
        assert_eq!(tabs_of(&opened, OTHER), 0);
        assert!(shown_and_focused(&mut opened, &pane).1);
    }

    #[gpui::test]
    fn a_branch_draft_with_no_tabs_composes_for_its_workspace(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        let draft = DraftThread {
            id: "draft-b".into(),
            project: OTHER.into(),
            repo: "r".into(),
            workspace: "w-branch".into(),
            parent: "c-parent".into(),
        };
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_data_outcome(store::Outcome::OpenDraft(draft), window, cx);
        });
        opened.window.run_until_parked();
        let (_, params) = composer(&opened, OTHER).unwrap();
        let read = |key| params.get(key);
        assert_eq!(
            [read("threadId"), read("workspaceId"), read("parentId")],
            [Some("draft-b"), Some("w-branch"), Some("c-parent")]
        );
        assert_eq!(tabs_of(&opened, OTHER), 0);
    }

    #[gpui::test]
    fn no_composer_is_seated_while_first_run_is_up(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        opened.space.select(OTHER);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            let view = cx.new(|_| oobe::View::add_host());
            shell.first_run = Some((Landing::FirstRun, view));
            shell.refresh(cx);
            assert!(shell.state.layout().composer(OTHER).is_none());
        });
        opened.window.run_until_parked();
        let (_, params) = composer(&opened, OTHER).expect("first run left");
        assert_eq!(surface(&params), Some("welcome"));
    }

    #[gpui::test]
    fn the_welcome_composer_carries_the_welcome_surface(cx: &mut TestAppContext) {
        let mut opened = empty_space(cx);
        let (seated, _) = composer(&opened, OTHER).unwrap();
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, ShellView::welcome_composer);
        opened.window.run_until_parked();
        let (pane, params) = composer(&opened, OTHER).unwrap();
        assert_eq!((pane, surface(&params)), (seated, Some("welcome")));
    }
}
