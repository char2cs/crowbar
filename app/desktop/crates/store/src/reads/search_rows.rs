use sidebar::SearchSpace;

use super::{host_of, host_of_slot, project_of, sorted_projects};
use crate::live::{HostSlot, PendingRow, State};
use crate::rows::{pending as pending_rows, project as project_rows};

pub(crate) fn of(state: &State) -> Vec<SearchSpace> {
    state
        .hosts
        .iter()
        .flat_map(|slot| host_spaces(state, slot))
        .collect()
}

fn host_spaces(
    state: &State,
    slot: &HostSlot,
) -> Vec<SearchSpace> {
    let host = host_of_slot(slot);
    sorted_projects(&slot.store)
        .into_iter()
        .map(|record| SearchSpace {
            host: host.clone(),
            project: project_of(state, slot, record),
            rows: project_rows::of(
                &slot.store,
                &record.id,
                &pending_for(state, slot, &record.id),
                &state.icons,
            ),
        })
        .collect()
}

fn pending_for(
    state: &State,
    slot: &HostSlot,
    project: &str,
) -> Vec<PendingRow> {
    let mut pending = pending_rows::of(&slot.store);
    if host_of(state, project).is_some_and(|owner| owner.spec.id == slot.spec.id) {
        pending.extend(state.local_rows.iter().cloned());
    }
    pending
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::live::{HostSlot, HostSpec};
    use crate::test_support::{state, store_of};

    #[test]
    fn search_rows_cover_every_host_and_space() {
        let (mut state, _) = state();
        let spec = HostSpec {
            id: "box".into(),
            name: "box".into(),
            endpoint: Some("box:3737".into()),
        };
        let mut remote = HostSlot::new(spec, state.hosts[0].client.clone());
        remote.store = store_of(&[
            ("project", "q", r#"{"id":"q","name":"Second","order":1}"#),
            ("project", "r", r#"{"id":"r","name":"Third","order":2}"#),
        ]);
        state.add_host(remote);
        let listed: Vec<(String, String)> = of(&state)
            .iter()
            .map(|space| (space.host.name.clone(), space.project.name.clone()))
            .collect();
        assert_eq!(
            listed,
            vec![
                ("This computer".to_owned(), "Demo".to_owned()),
                ("box".to_owned(), "Second".to_owned()),
                ("box".to_owned(), "Third".to_owned()),
            ]
        );
    }
}
