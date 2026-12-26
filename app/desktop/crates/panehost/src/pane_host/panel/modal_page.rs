use layout::PaneInstance;
use protocol::{PaneId, PaneState, PaneTypeId, Params};

use crate::catalog::{Multiplicity, PaneKind, PaneLifecycle, PaneType, Surface};
use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::reconcile::VisiblePane;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ModalPage {
    pub extension: String,
    pub modal: String,
    pub entry: String,
    pub params: Vec<(String, String)>,
}

impl ModalPage {
    pub fn pane_id(&self) -> Result<PaneId> {
        Ok(PaneId::new(format!(
            "modal:{}.{}",
            self.extension, self.modal
        ))?)
    }

    fn pane_type(&self) -> Result<PaneType> {
        Ok(PaneType {
            id: PaneTypeId::new(format!("ext.{}.{}", self.extension, self.modal))?,
            title: self.modal.clone(),
            entry: self.entry.clone(),
            kind: PaneKind::Web,
            lifecycle: PaneLifecycle::DestroyOnHide,
            multiplicity: Multiplicity::Single,
            surface: Some(Surface::View),
        })
    }

    fn instance(&self) -> Result<PaneInstance> {
        let params = self
            .params
            .iter()
            .try_fold(Params::default(), |params, (key, value)| {
                params.with(key, value)
            })?;
        Ok(PaneInstance {
            pane_id: self.pane_id()?,
            type_id: self.pane_type()?.id,
            params,
            state: PaneState::default(),
        })
    }
}

impl PaneHost {
    pub(crate) fn host_modals<'a>(
        &mut self,
        visible: impl Iterator<Item = &'a VisiblePane>,
    ) -> Result<()> {
        visible
            .filter_map(|shown| shown.modal.as_ref())
            .try_for_each(|page| self.host_modal(page))
    }

    fn host_modal(
        &mut self,
        page: &ModalPage,
    ) -> Result<()> {
        let pane_type = page.pane_type()?;
        if self.registry.get(&pane_type.id) != Some(&pane_type) {
            self.registry.unregister(&pane_type.id);
            self.registry.register(pane_type)?;
        }
        let instance = page.instance()?;
        self.panels.insert(instance.pane_id.clone(), instance);
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use protocol::Lifecycle;
    use webview::Call;

    use super::*;
    use crate::test_support::{Fixture, fixture, last_lifecycle, lifecycle_events, register};

    fn page(params: &[(&str, &str)]) -> ModalPage {
        ModalPage {
            extension: "git".into(),
            modal: "discard".into(),
            entry: "ui/discard.html".into(),
            params: params
                .iter()
                .map(|(key, value)| ((*key).to_owned(), (*value).to_owned()))
                .collect(),
        }
    }

    fn a_modal_page_is_hosted_at_its_extension_route_with_its_ids() {
        let mut f = fixture();
        let report = f.sync_modal(page(&[("folderId", "f1")]));
        assert!(report.failure.is_none(), "{:?}", report.failure);
        let navigated = f.mock.calls().into_iter().find_map(|call| match call {
            Call::Navigate { url, .. } => Some(url),
            _ => None,
        });
        assert_eq!(
            navigated.as_deref(),
            Some("crowbar://local/panes/ext/git/discard.html?t=ext.git.discard&g=1")
        );
        register(&mut f, "modal:git.discard", "ext.git.discard");
        let (_, params) = last_lifecycle(&f.mock).unwrap();
        assert_eq!(params.get("folderId"), Some("f1"));
    }

    fn opened(
        f: &mut Fixture,
        folder: &str,
    ) {
        f.sync_modal(page(&[("folderId", folder)]));
        register(f, "modal:git.discard", "ext.git.discard");
    }

    fn navigations(f: &Fixture) -> usize {
        let calls = f.mock.calls().into_iter();
        let created = calls.filter(|call| matches!(call, Call::Navigate { .. }));
        created.count()
    }

    fn a_closed_dialog_keeps_no_page_and_the_next_one_starts_from_nothing() {
        let mut f = fixture();
        opened(&mut f, "a");
        f.sync_panel(None);
        assert_eq!(f.host.web_view_count(), 0, "destroyed, not kept warm");
        assert!(!f.host.is_panel(&PaneId::new("modal:git.discard").unwrap()));
        assert_eq!(last_lifecycle(&f.mock).unwrap().0, Lifecycle::Destroy);
        opened(&mut f, "b");
        let (event, params) = last_lifecycle(&f.mock).unwrap();
        assert_eq!(event, Lifecycle::Mount);
        assert_eq!(params.get("folderId"), Some("b"));
        assert_eq!(navigations(&f), 2, "a new page");
        let mounts = lifecycle_events(&f.mock).into_iter();
        let mounts = mounts.filter(|event| *event == Lifecycle::Mount);
        assert_eq!(mounts.count(), 2);
    }

    fn a_page_with_an_id_the_protocol_refuses_is_not_hosted() {
        let mut f = fixture();
        let report = f.sync_modal(page(&[("folderId", "not valid!")]));
        assert!(report.failure.is_some());
    }

    const CASES: [fn(); 3] = [
        a_modal_page_is_hosted_at_its_extension_route_with_its_ids,
        a_closed_dialog_keeps_no_page_and_the_next_one_starts_from_nothing,
        a_page_with_an_id_the_protocol_refuses_is_not_hosted,
    ];

    #[test]
    fn a_modal_page_is_hosted_for_as_long_as_its_dialog() {
        for case in CASES {
            case();
        }
    }
}
