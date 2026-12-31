use std::collections::BTreeSet;

use layout::{Command, Layout};
use protocol::{ExtensionId, PaneId, PaneTypeId};

use crate::catalog::{IdeTab, IdeTabs, PaneType, Surface};
use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::panehost::find::tab_context::TabContext;
use crate::panehost::find::view_params::marks_view;

impl PaneHost {
    #[must_use]
    pub fn ide_tab(
        &self,
        extension: &ExtensionId,
        tab: &str,
    ) -> Option<IdeTab> {
        self.ide_tabs.find(&self.extension_host, (extension, tab))
    }

    #[must_use]
    pub fn ide_tab_opened_by(
        &self,
        command: &str,
    ) -> Option<IdeTab> {
        self.ide_tabs.opened_by(&self.extension_host, command)
    }

    #[must_use]
    pub fn offered_ide_tabs(
        &self,
        context: &TabContext,
    ) -> Vec<IdeTab> {
        let tabs = self.ide_tabs.of(&self.extension_host).into_iter();
        tabs.filter(|tab| tab.is_offered_in(context)).collect()
    }

    #[must_use]
    pub fn own_ide_tab(
        &self,
        from: &PaneId,
        type_id: &PaneTypeId,
    ) -> Option<IdeTab> {
        let own = self.type_of(from)?.extension()?;
        let tab = type_id.as_str().strip_prefix(&format!("ext.{own}."))?;
        self.ide_tab(&own, tab)
    }

    #[must_use]
    pub fn ide_tabs_read(&self) -> bool {
        self.ide_tabs.declared(&self.extension_host)
    }

    #[must_use]
    pub fn type_of(
        &self,
        pane: &PaneId,
    ) -> Option<&PaneTypeId> {
        self.panes.get(pane).map(|runtime| &runtime.type_id)
    }

    #[must_use]
    pub fn withdrawn_ide_tab(
        &self,
        type_id: &PaneTypeId,
    ) -> bool {
        if type_id.extension().is_none() || !self.ide_tabs_read() {
            return false;
        }
        let ide_tab = self
            .registry
            .get(type_id)
            .is_none_or(|found| found.surface == Some(Surface::IdeTab));
        let offered = self
            .ide_tabs
            .of(&self.extension_host)
            .iter()
            .any(|tab| tab.type_id().as_ref().ok() == Some(type_id));
        ide_tab && !offered
    }

    #[must_use]
    pub fn withdrawn_tab_closes(
        &self,
        layout: &Layout,
    ) -> Vec<Command> {
        layout
            .tabs()
            .iter()
            .flat_map(layout::Tab::pane_ids)
            .filter_map(|pane| layout.pane(&pane))
            .filter(|instance| !marks_view(&instance.params))
            .filter(|instance| self.withdrawn_ide_tab(&instance.type_id))
            .map(|instance| Command::ClosePane {
                pane: instance.pane_id.clone(),
            })
            .collect()
    }

    pub(crate) fn host_ide_tabs(&mut self) -> Result<()> {
        let wanted = wanted_types(&self.ide_tabs, &self.extension_host)?;
        let kept: BTreeSet<PaneTypeId> = wanted.iter().map(|wanted| wanted.id.clone()).collect();
        for gone in self.ide_tab_types.difference(&kept) {
            self.registry.unregister(gone);
        }
        wanted
            .into_iter()
            .try_for_each(|pane_type| self.register_current(pane_type))?;
        self.ide_tab_types = kept;
        Ok(())
    }

    pub(super) fn register_current(
        &mut self,
        pane_type: PaneType,
    ) -> Result<()> {
        if self.registry.get(&pane_type.id) == Some(&pane_type) {
            return Ok(());
        }
        self.registry.unregister(&pane_type.id);
        self.registry.register(pane_type)
    }
}

fn wanted_types(
    tabs: &IdeTabs,
    host: &protocol::HostId,
) -> Result<Vec<PaneType>> {
    tabs.of(host).iter().map(IdeTab::pane_type).collect()
}

#[cfg(test)]
mod tests {
    use protocol::ExtensionId;

    use super::*;
    use crate::catalog::Offer;
    use crate::test_support::{chat_layout, fixture, instance, review_tab};

    fn registered(f: &crate::test_support::Fixture) -> Option<Surface> {
        let id = PaneTypeId::new("ext.git.review").unwrap();
        f.host.registry().get(&id).and_then(|found| found.surface)
    }

    #[test]
    fn declared_tabs_are_registered_on_the_ide_tab_surface_until_withdrawn() {
        let mut f = fixture();
        let host = protocol::HostId::new("local").unwrap();
        f.host.host_ide_tabs().unwrap();
        assert_eq!(
            registered(&f),
            Some(Surface::IdeTab),
            "hand registered stays"
        );
        f.host
            .registry_mut()
            .unregister(&PaneTypeId::new("ext.git.review").unwrap());
        f.host.host_ide_tabs().unwrap();
        assert_eq!(registered(&f), None, "nothing declared");
        f.host.ide_tabs.declare(&host, [review_tab()]);
        f.host.host_ide_tabs().unwrap();
        f.host.host_ide_tabs().unwrap();
        assert_eq!(registered(&f), Some(Surface::IdeTab), "declared");
        f.host.ide_tabs.declare(&host, []);
        f.host.host_ide_tabs().unwrap();
        assert_eq!(registered(&f), None, "withdrawn with its extension");
    }

    #[test]
    fn the_host_answers_for_its_own_tabs_commands_and_withdrawals() {
        let f = fixture();
        let host = protocol::HostId::new("local").unwrap();
        let git = ExtensionId::new("git").unwrap();
        let review = PaneTypeId::new("ext.git.review").unwrap();
        let chat = PaneTypeId::new("core.chat").unwrap();
        let board = PaneTypeId::new("ext.git.board").unwrap();
        assert!(!f.host.ide_tabs_read(), "unread");
        assert!(!f.host.withdrawn_ide_tab(&review), "not read yet");
        f.host.ide_tabs.declare(&host, [review_tab()]);
        assert!(f.host.ide_tabs_read(), "read");
        assert!(f.host.ide_tab(&git, "review").is_some(), "tab");
        let by_command = f.host.ide_tab_opened_by("git.openReview");
        assert_eq!(by_command.map(|tab| tab.id).as_deref(), Some("review"));
        assert!(!f.host.withdrawn_ide_tab(&review), "offered");
        f.host.ide_tabs.declare(&host, []);
        assert!(f.host.withdrawn_ide_tab(&review), "no longer offered");
        assert!(!f.host.withdrawn_ide_tab(&chat), "a core pane");
        assert!(
            !f.host.withdrawn_ide_tab(&board),
            "a view stays with its own packet"
        );
    }

    #[test]
    fn a_layout_is_offered_the_tabs_of_its_context_and_loses_the_withdrawn_ones() {
        let f = fixture();
        let host = protocol::HostId::new("local").unwrap();
        let folder_tab = IdeTab {
            id: "notes".to_owned(),
            offer: Offer::Folder,
            ..review_tab()
        };
        let (mut layout, _) = chat_layout("t1");
        let chat = layout.pane_ids().next().unwrap();
        f.host.ide_tabs.declare(&host, [review_tab(), folder_tab]);
        let context = TabContext {
            key: "threadId",
            value: "t1".to_owned(),
            offer: Offer::Thread,
            onto: chat.clone(),
        };
        let offered = f.host.offered_ide_tabs(&context);
        assert_eq!(offered, [review_tab()], "only what a thread is offered");
        layout
            .apply(Command::OpenPaneInGroup {
                instance: instance("p9", "ext.git.review"),
                onto: chat,
                index: None,
            })
            .unwrap();
        assert_eq!(f.host.withdrawn_tab_closes(&layout), [], "still offered");
        f.host.ide_tabs.declare(&host, []);
        let pane = PaneId::new("p9").unwrap();
        assert_eq!(
            f.host.withdrawn_tab_closes(&layout),
            [Command::ClosePane { pane }],
            "only the review, never the chat"
        );
    }

    #[test]
    fn a_page_finds_only_the_tabs_of_its_own_extension() {
        let mut f = fixture();
        let host = protocol::HostId::new("local").unwrap();
        f.host.ide_tabs.declare(&host, [review_tab()]);
        f.sync(
            &[
                instance("p1", "ext.git.review"),
                instance("p2", "core.chat"),
            ],
            &["p1"],
            Some("p1"),
        );
        let cases = [
            ("p1", "ext.git.review", true),
            ("p1", "ext.other.review", false),
            ("p1", "ext.git.unknown", false),
            ("p2", "ext.git.review", false),
        ];
        for (from, wanted, found) in cases {
            let from = PaneId::new(from).unwrap();
            let type_id = PaneTypeId::new(wanted).unwrap();
            let tab = f.host.own_ide_tab(&from, &type_id);
            assert_eq!(tab.is_some(), found, "{from} {wanted}");
        }
    }
}
