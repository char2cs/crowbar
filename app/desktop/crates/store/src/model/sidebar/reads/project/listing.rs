use sidebar::{Host, HostId, HostKind, Project, ProjectId};

use crate::model::live::{HostSlot, SpaceRecord, State};
use crate::model::sidebar::reads::project::selection::{shown, slot_of, sorted_projects};
use crate::model::sidebar::reads::space_icons;

pub(crate) fn project_of(
    state: &State,
    slot: &HostSlot,
    record: &SpaceRecord,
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

pub(crate) fn projects(state: &State) -> Vec<Project> {
    shown(state).map_or_else(Vec::new, |slot| listed_on(state, slot))
}

pub(crate) fn projects_among(
    state: &State,
    leading: usize,
    named: &[ProjectId],
) -> (Vec<Project>, usize) {
    let Some(slot) = shown(state) else {
        return (Vec::new(), 0);
    };
    let store = state.intents.view(slot);
    let sorted = sorted_projects(&store);
    let total = sorted.len();
    let read = sorted
        .into_iter()
        .enumerate()
        .filter(|(at, record)| {
            *at < leading || named.iter().any(|id| id.as_str() == record.id.as_str())
        })
        .map(|(_, record)| project_of(state, slot, record))
        .collect();
    (read, total)
}

pub(crate) fn projects_on(
    state: &State,
    host: &str,
) -> Vec<Project> {
    slot_of(state, host).map_or_else(Vec::new, |slot| listed_on(state, slot))
}

fn listed_on(
    state: &State,
    slot: &HostSlot,
) -> Vec<Project> {
    sorted_projects(&state.intents.view(slot))
        .into_iter()
        .map(|record| project_of(state, slot, record))
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    #[test]
    fn a_host_lists_its_spaces_and_says_where_it_runs() {
        let (state, _) = state();
        let listed = projects(&state);
        assert_eq!(listed.len(), 1);
        assert_eq!(listed[0].id.as_str(), "p");
        assert_eq!(host_of_slot(&state.hosts[0]).kind, HostKind::Local);
        assert_eq!(projects_on(&state, "local"), listed);
        assert_eq!(projects_on(&state, "ghost").len(), 0);
        assert_eq!(
            projects_among(&state, 0, &[ProjectId::from("p")]),
            (listed, 1)
        );
        assert_eq!(projects_among(&state, 0, &[]).0.len(), 0);
    }
}
