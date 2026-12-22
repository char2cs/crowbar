use layout::PaneInstance;
use protocol::PaneId;

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::reconcile::LayoutSnapshot;

pub(crate) const READ_ONLY_REASON: &str = "readOnlyReason";

impl PaneHost {
    pub(crate) fn host_read_only(
        &mut self,
        snapshot: &LayoutSnapshot<'_>,
    ) -> Result<()> {
        for pane in std::mem::take(&mut self.read_only) {
            self.panels.remove(&pane);
        }
        let named: Vec<PaneInstance> = snapshot
            .visible
            .iter()
            .filter_map(|shown| told_instance(snapshot, &shown.pane))
            .collect::<Result<_>>()?;
        for held in named {
            self.read_only.insert(held.pane_id.clone());
            self.panels.insert(held.pane_id.clone(), held);
        }
        Ok(())
    }
}

fn told_instance(
    snapshot: &LayoutSnapshot<'_>,
    pane: &PaneId,
) -> Option<Result<PaneInstance>> {
    let instance = snapshot.layout.pane(pane)?;
    let reason = snapshot.kinds.read_only_reason(instance)?;
    let params = instance.params.clone().with(READ_ONLY_REASON, reason);
    Some(params.map_err(Into::into).map(|params| PaneInstance {
        params,
        ..instance.clone()
    }))
}

#[cfg(test)]
mod tests {
    use layout::PaneInstance;
    use protocol::PaneId;

    use super::*;
    use crate::pane_host::catalog::PaneKind;
    use crate::pane_host::reconcile::PaneKinds;
    use crate::test_support::{fixture, instance, last_lifecycle, register};

    #[derive(Debug)]
    struct Locks(std::cell::Cell<bool>);

    impl PaneKinds for Locks {
        fn kind_of(
            &self,
            _pane: &PaneId,
        ) -> Option<PaneKind> {
            None
        }

        fn read_only_reason(
            &self,
            _instance: &PaneInstance,
        ) -> Option<String> {
            self.0.get().then(|| "locked".to_owned())
        }
    }

    #[test]
    fn a_page_is_told_the_reason_while_the_shell_names_one_and_loses_it_after() {
        let mut f = fixture();
        let panes = [instance("c1", "core.chat")];
        let locks = Locks(std::cell::Cell::new(false));
        f.sync_kinds(&panes, &["c1"], &locks);
        register(&mut f, "c1", "core.chat");
        let steps = [(false, None), (true, Some("locked")), (false, None)];
        for (locked, expected) in steps {
            locks.0.set(locked);
            f.sync_kinds(&panes, &["c1"], &locks);
            let (_, params) = last_lifecycle(&f.mock).unwrap();
            assert_eq!(params.get(READ_ONLY_REASON), expected, "locked: {locked}");
        }
    }
}
