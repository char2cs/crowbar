use std::collections::BTreeSet;

use protocol::{ExtensionId, PaneId, PaneTypeId};

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::catalog::{IdeTab, IdeTabs, PaneType, Surface};

impl PaneHost {
    #[must_use]
    pub fn ide_tab(
        &self,
        extension: &ExtensionId,
        tab: &str,
    ) -> Option<IdeTab> {
        self.ide_tabs.find(&self.config.host, (extension, tab))
    }

    #[must_use]
    pub fn ide_tab_opened_by(
        &self,
        command: &str,
    ) -> Option<IdeTab> {
        self.ide_tabs.opened_by(&self.config.host, command)
    }

    #[must_use]
    pub fn ide_tabs_read(&self) -> bool {
        self.ide_tabs.declared(&self.config.host)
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
            .of(&self.config.host)
            .iter()
            .any(|tab| tab.type_id().as_ref().ok() == Some(type_id));
        ide_tab && !offered
    }

    pub(crate) fn host_ide_tabs(&mut self) -> Result<()> {
        let wanted = wanted_types(&self.ide_tabs, &self.config.host)?;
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
    use crate::pane_host::catalog::Offer;
    use crate::test_support::fixture;

    fn review_tab() -> IdeTab {
        IdeTab {
            extension: ExtensionId::new("git").unwrap(),
            id: "review".to_owned(),
            title: "Review".to_owned(),
            entry: "ui/index.html#review".to_owned(),
            offer: Offer::Thread,
            opened_by: vec!["git.openReview".to_owned()],
        }
    }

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
}
