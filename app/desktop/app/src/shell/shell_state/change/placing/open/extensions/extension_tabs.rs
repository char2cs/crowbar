use layout::{Command, PaneInstance};
use panehost::IdeTab;
use protocol::{PaneId, PaneState, PaneTypeId, Params};

use crate::error::Result;
use crate::panes::strip::tracking::focus::tab_context::{TabContext, tab_context};
use crate::panes::surface::kinds::extension::extension_view::params::marks_view;
use crate::panes::surface::kinds::host::pane_opener::extension_tab_commands;
use crate::shell::shell_state::ShellState;

impl ShellState {
    pub(crate) fn open_extension_tab(
        &mut self,
        from: &PaneId,
        (tab, extra): (&IdeTab, Params),
    ) {
        match self.extension_tab_commands(from, (tab, extra)) {
            Ok(commands) => self.apply(commands),
            Err(error) => tracing::warn!(%error, "the extension tab could not be opened"),
        }
    }

    pub(crate) fn follow_extension_tab(
        &mut self,
        from: &PaneId,
        (tab, extra): (&IdeTab, Params),
    ) {
        match self.extension_tab_commands(from, (tab, extra)) {
            Ok(commands) => self.apply_unasked(commands),
            Err(error) => tracing::warn!(%error, "the followed tab could not be opened"),
        }
    }

    pub(crate) fn extension_tab_commands(
        &self,
        from: &PaneId,
        (tab, extra): (&IdeTab, Params),
    ) -> Result<Vec<Command>> {
        let Some(context) = self.offered_context(from, tab) else {
            return Ok(Vec::new());
        };
        let params = extra.with(context.key, &context.value)?;
        let instance = PaneInstance {
            pane_id: PaneId::new(self.serials.next_pane())?,
            type_id: tab.type_id()?,
            params,
            state: PaneState::default(),
        };
        let held = (context.key, context.value.as_str());
        let layout = self.history.layout();
        Ok(extension_tab_commands(
            layout,
            &context.onto,
            (instance, held),
        ))
    }

    fn offered_context(
        &self,
        from: &PaneId,
        tab: &IdeTab,
    ) -> Option<TabContext> {
        let layout = self.history.layout();
        let holding = layout.tab_of(from).or_else(|| self.showing());
        let context = tab_context(layout, holding, from);
        let offered = context.filter(|context| tab.offer.admits(context.offer));
        if offered.is_none() {
            tracing::info!(tab = %tab.id, "the extension tab is not offered here");
        }
        offered
    }

    pub(crate) fn offered_tab_of(
        &self,
        from: &PaneId,
        type_id: &PaneTypeId,
    ) -> Option<IdeTab> {
        let own = self.host.type_of(from)?.extension()?;
        let tab = type_id.as_str().strip_prefix(&format!("ext.{own}."))?;
        self.host.ide_tab(&own, tab)
    }

    pub(crate) fn withdrawn_extension_tabs(&self) -> Vec<Command> {
        let layout = self.history.layout();
        layout
            .tabs()
            .iter()
            .flat_map(layout::Tab::pane_ids)
            .filter_map(|pane| layout.pane(&pane))
            .filter(|instance| !marks_view(&instance.params))
            .filter(|instance| self.host.withdrawn_ide_tab(&instance.type_id))
            .map(|instance| Command::ClosePane {
                pane: instance.pane_id.clone(),
            })
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use panehost::Offer;

    use super::*;
    use crate::panes::surface::kinds::core::core_panes::folder_type;
    use crate::system::test_support::{
        GIT_REVIEW, git_review, git_tables, local, mock_host_over, open_chat, shell_rig,
    };

    fn board_of(folder: &str) -> Params {
        let board = panehost::ExtensionView {
            extension: protocol::ExtensionId::new("dw").unwrap(),
            id: "board".to_owned(),
            entry: "ui/index.html#board".to_owned(),
            scope: panehost::ViewScope::Folder,
        };
        crate::panes::surface::kinds::extension::extension_view::params::folder_view(folder, &board)
            .unwrap()
    }

    fn chat_pane(rig: &crate::system::test_support::ShellRig) -> PaneId {
        rig.shell.showing().unwrap().pane_ids()[0].clone()
    }

    fn reviews(shell: &ShellState) -> Vec<PaneInstance> {
        let layout = shell.layout();
        let panes = layout.tabs().iter().flat_map(layout::Tab::pane_ids);
        let found = panes.filter_map(|pane| layout.pane(&pane));
        found
            .filter(|instance| instance.type_id.as_str() == GIT_REVIEW)
            .cloned()
            .collect()
    }

    #[test]
    fn a_tab_opens_beside_its_chat_and_a_second_open_updates_and_focuses_it() {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        let chat = chat_pane(&rig);
        let path = Params::default().with("path", "readme").unwrap();
        for extra in [Params::default(), path] {
            rig.shell.open_extension_tab(&chat, (&git_review(), extra));
        }
        let opened = reviews(&rig.shell);
        assert_eq!(opened.len(), 1, "one review for the thread");
        assert_eq!(opened[0].params.get("threadId"), Some("t1"), "the thread");
        assert_eq!(opened[0].params.get("path"), Some("readme"), "the path");
        let group = rig.shell.showing().unwrap().group_of(&opened[0].pane_id);
        assert_eq!(
            group.and_then(layout::PaneGroup::chat),
            Some(&chat),
            "in the chat's IDE"
        );
        assert_eq!(
            rig.shell.showing().unwrap().focused(),
            Some(&opened[0].pane_id),
            "focused"
        );
    }

    fn reviews_opened_for(offer: Offer) -> usize {
        let mut rig = shell_rig();
        open_chat(&mut rig.shell, "t1");
        let chat = chat_pane(&rig);
        let tab = IdeTab {
            offer,
            ..git_review()
        };
        rig.shell
            .open_extension_tab(&chat, (&tab, Params::default()));
        reviews(&rig.shell).len()
    }

    #[test]
    fn a_tab_is_opened_only_where_its_extension_offers_it() {
        let cases = [
            ("a thread tab in a thread", Offer::Thread, 1),
            ("an any tab in a thread", Offer::Any, 1),
            ("a folder tab in a thread", Offer::Folder, 0),
        ];
        for (name, offer, opened) in cases {
            assert_eq!(reviews_opened_for(offer), opened, "{name}");
        }
    }

    #[test]
    fn a_folder_tab_opens_beside_the_folder_view_it_came_from_with_that_folder() {
        let mut rig = shell_rig();
        rig.shell.open_view(folder_type().unwrap(), board_of("f1"));
        let board = rig.shell.showing().unwrap().pane_ids()[0].clone();
        let notes = IdeTab {
            id: "notes".to_owned(),
            offer: Offer::Folder,
            ..git_review()
        };
        let thread_only = IdeTab {
            id: "thread-only".to_owned(),
            ..git_review()
        };
        rig.shell
            .open_extension_tab(&board, (&thread_only, Params::default()));
        rig.shell
            .open_extension_tab(&board, (&notes, Params::default()));
        let layout = rig.shell.layout();
        let held = layout.tabs().iter().flat_map(layout::Tab::pane_ids);
        let tabs: Vec<PaneInstance> = held
            .filter_map(|pane| layout.pane(&pane).cloned())
            .filter(|instance| instance.type_id.as_str().starts_with("ext.git."))
            .collect();
        assert_eq!(tabs.len(), 1, "only the folder tab is offered there");
        assert_eq!(tabs[0].type_id.as_str(), "ext.git.notes");
        assert_eq!(tabs[0].params.get("folderId"), Some("f1"));
        let group = rig.shell.showing().unwrap().group_of(&tabs[0].pane_id);
        let beside = group.is_some_and(|group| group.chat() == Some(&board));
        assert!(beside, "in the view's own pane");
    }

    #[test]
    fn the_tabs_of_a_view_stay_open_when_its_extension_is_off() {
        let mut rig = shell_rig();
        rig.shell.open_view(folder_type().unwrap(), board_of("f1"));
        assert_eq!(rig.shell.withdrawn_extension_tabs(), []);
    }

    #[test]
    fn tabs_of_an_extension_that_left_the_table_are_closed_and_others_stay() {
        let mock = std::rc::Rc::new(webview::MockPlatform::default());
        let tables = git_tables();
        let files = std::sync::Arc::new(crate::system::test_support::MemoryFiles::default());
        let space = std::rc::Rc::new(crate::system::test_support::FakeSpace::default());
        let host = mock_host_over(&mock, tables.clone());
        let mut shell = ShellState::new(host, files.store(), space).unwrap();
        open_chat(&mut shell, "t1");
        let chat = shell.showing().unwrap().pane_ids()[0].clone();
        shell.open_extension_tab(&chat, (&git_review(), Params::default()));
        assert!(shell.withdrawn_extension_tabs().is_empty(), "offered");
        tables.ide_tabs.declare(&local(), []);
        let closing = shell.withdrawn_extension_tabs();
        let review = reviews(&shell)[0].pane_id.clone();
        assert_eq!(
            closing,
            vec![Command::ClosePane { pane: review }],
            "only the review"
        );
    }
}
