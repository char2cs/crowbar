use crate::catalog::{Multiplicity, PaneKind, PaneLifecycle};

pub(super) struct CoreType {
    pub(super) id: &'static str,
    pub(super) title: &'static str,
    pub(super) entry: &'static str,
    pub(super) kind: PaneKind,
    pub(super) lifecycle: PaneLifecycle,
    pub(super) multiplicity: Multiplicity,
}
