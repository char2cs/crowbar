use std::collections::BTreeSet;

use protocol::{ExtensionId, HostId, PaneTypeId};

use crate::catalog::{ExtensionView, ExtensionViews, PaneType, ViewScope};
use crate::error::Result;
use crate::pane_host::PaneHost;

impl PaneHost {
    pub fn take_extensions_from(
        &mut self,
        host: HostId,
    ) {
        self.extension_host = host;
    }

    pub(crate) fn host_of(
        &self,
        pane_type: &PaneType,
    ) -> &HostId {
        let is_brought = pane_type.id.extension().is_some();
        if is_brought {
            return &self.extension_host;
        }
        &self.config.host
    }

    #[must_use]
    pub fn extension_view(
        &self,
        extension: &ExtensionId,
        view: &str,
    ) -> Option<ExtensionView> {
        self.views.find(&self.extension_host, (extension, view))
    }

    #[must_use]
    pub fn extension_view_of(
        &self,
        extension: &ExtensionId,
        scope: ViewScope,
    ) -> Option<ExtensionView> {
        self.views
            .of_scope(&self.extension_host, (extension, scope))
    }

    pub(crate) fn host_views(&mut self) -> Result<()> {
        let wanted = wanted_types(&self.views, &self.extension_host)?;
        let kept: BTreeSet<PaneTypeId> = wanted.iter().map(|wanted| wanted.id.clone()).collect();
        for gone in self.view_types.difference(&kept) {
            self.registry.unregister(gone);
        }
        wanted
            .into_iter()
            .try_for_each(|pane_type| self.register_current(pane_type))?;
        self.view_types = kept;
        Ok(())
    }
}

fn wanted_types(
    views: &ExtensionViews,
    host: &HostId,
) -> Result<Vec<PaneType>> {
    views
        .of(host)
        .iter()
        .map(ExtensionView::pane_type)
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::catalog::Surface;
    use crate::test_support::fixture;

    fn board() -> ExtensionView {
        ExtensionView {
            extension: ExtensionId::new("dw").unwrap(),
            id: "board".to_owned(),
            entry: "ui/index.html#board".to_owned(),
            scope: ViewScope::Folder,
        }
    }

    fn registered(f: &crate::test_support::Fixture) -> Option<Surface> {
        let id = PaneTypeId::new("ext.dw.board").unwrap();
        f.host.registry().get(&id).and_then(|found| found.surface)
    }

    #[test]
    fn declared_views_are_registered_on_the_view_surface_until_withdrawn() {
        let mut f = fixture();
        let host = HostId::new("local").unwrap();
        let dw = ExtensionId::new("dw").unwrap();
        f.host.host_views().unwrap();
        assert_eq!(registered(&f), None, "nothing declared");
        let hand_registered = PaneTypeId::new("ext.git.board").unwrap();
        assert!(f.host.registry().get(&hand_registered).is_some(), "kept");
        f.host.views.declare(&host, [board()]);
        f.host.host_views().unwrap();
        f.host.host_views().unwrap();
        assert_eq!(registered(&f), Some(Surface::View), "declared");
        assert!(f.host.extension_view(&dw, "board").is_some(), "found");
        assert!(f.host.extension_view(&dw, "run").is_none(), "unknown");
        f.host.views.declare(&host, []);
        f.host.host_views().unwrap();
        assert_eq!(registered(&f), None, "withdrawn with its extension");
    }

    #[test]
    fn the_host_finds_an_extensions_view_for_a_scope() {
        let f = fixture();
        let host = HostId::new("local").unwrap();
        let dw = ExtensionId::new("dw").unwrap();
        let run = ExtensionView {
            id: "run".to_owned(),
            scope: ViewScope::Thread,
            ..board()
        };
        f.host.views.declare(&host, [board(), run]);
        let thread = f.host.extension_view_of(&dw, ViewScope::Thread);
        assert_eq!(thread.map(|found| found.id).as_deref(), Some("run"));
    }

    const CASES: &[(&str, &str)] = &[("ext.dw.board", "studio"), ("core.chat", "local")];

    #[test]
    fn an_extension_comes_from_the_computer_that_is_shown_and_the_chat_from_its_own() {
        let mut f = fixture();
        let studio = HostId::new("studio").unwrap();
        let dw = ExtensionId::new("dw").unwrap();
        f.host.views.declare(&studio, [board()]);
        assert!(f.host.extension_view(&dw, "board").is_none());
        f.host.take_extensions_from(studio);
        assert!(f.host.extension_view(&dw, "board").is_some());
        f.host.host_views().unwrap();
        for &(kind, computer) in CASES {
            let kind = PaneTypeId::new(kind).unwrap();
            let kind = f.host.registry().get(&kind).expect("a kind of page");
            assert_eq!(f.host.host_of(kind).as_str(), computer);
        }
    }
}
