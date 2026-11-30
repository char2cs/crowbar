use sidebar::{Host, HostId, HostKind, Project, ProjectId};

use super::space_icons;
use crate::live::{Entities, HostSlot, ProjectRecord, State};

pub(crate) fn sorted_projects(store: &Entities) -> Vec<&ProjectRecord> {
    let mut records: Vec<_> = store.projects.values().collect();
    records.sort_by(|a, b| (a.order, &a.id).cmp(&(b.order, &b.id)));
    records
}

pub(crate) fn project_of(
    state: &State,
    slot: &HostSlot,
    record: &ProjectRecord,
) -> Project {
    Project {
        id: ProjectId::from(record.id.as_str()),
        name: record.name.clone(),
        mark: space_icons::mark(state, record),
        host: HostId::from(slot.spec.id.as_str()),
    }
}

pub(crate) fn host_of_slot(slot: &HostSlot) -> Host {
    Host {
        id: HostId::from(slot.spec.id.as_str()),
        name: slot.spec.name.clone(),
        kind: host_kind(slot),
        state: slot.link.host_state(),
        endpoint: slot.spec.endpoint.clone(),
    }
}

fn host_kind(slot: &HostSlot) -> HostKind {
    if slot.spec.endpoint.is_some() {
        return HostKind::Remote;
    }
    HostKind::Local
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::store_of;

    #[test]
    fn spaces_are_listed_by_order_then_id() {
        let store = store_of(&[
            ("project", "b", r#"{"id":"b","name":"Late","order":2}"#),
            ("project", "c", r#"{"id":"c","name":"Early","order":1}"#),
            ("project", "a", r#"{"id":"a","name":"Tie","order":1}"#),
        ]);
        let ids: Vec<&str> = sorted_projects(&store)
            .into_iter()
            .map(|record| record.id.as_str())
            .collect();
        assert_eq!(ids, ["a", "c", "b"]);
    }
}
