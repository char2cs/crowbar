use sidebar::SearchSpace;

use super::super::project::listing::project_of;
use super::super::{host_of, host_of_slot};
use crate::model::live::{Entities, HostSlot, PendingRow, State};
use crate::model::sidebar::reads::project::selection::sorted_projects;
use crate::model::sidebar::rows::appearance::decor::Decor;
use crate::model::sidebar::rows::spaces::{pending as pending_rows, space_rows};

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
    let store = state.shown_store(slot);
    let placings = state.intents.placings(&slot.spec.id);
    sorted_projects(&store)
        .into_iter()
        .map(|record| SearchSpace {
            host: host.clone(),
            project: project_of(state, slot, record),
            rows: space_rows::of(
                &store,
                &record.id,
                (&pending_for(state, (slot, &store), &record.id), &placings),
                &Decor::of(slot, &record.id, &state.icons),
            ),
        })
        .collect()
}

fn pending_for(
    state: &State,
    (slot, store): (&HostSlot, &Entities),
    project: &str,
) -> Vec<PendingRow> {
    let mut pending = pending_rows::of(store);
    if host_of(state, project).is_some_and(|owner| owner.spec.id == slot.spec.id) {
        pending.extend(state.local_rows.iter().cloned());
    }
    pending
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::live::HostSpec;
    use crate::test_support::{state, store_of};

    type Listed = (&'static str, &'static str, &'static [&'static str]);
    type Seen<'a> = (&'a str, &'a str, Vec<&'a str>);

    const CASES: [Listed; 4] = [
        (
            "This computer",
            "Demo",
            &["crowbar", "Stuff", "Idea", "Thread", "Hello", "New thread"],
        ),
        ("box", "Copy of Demo", &["crowbar"]),
        ("box", "Second", &["Remote talk"]),
        ("box", "Third", &[]),
    ];

    fn paired() -> State {
        let (mut state, _) = state();
        let spec = HostSpec {
            id: "box".into(),
            name: "box".into(),
            endpoint: Some("box:3737".into()),
        };
        let mut remote = crate::test_support::slot_on(spec, state.hosts[0].client.clone());
        remote.store = store_of(&[
            (
                "space",
                "p",
                r#"{"id":"p","name":"Copy of Demo","order":0}"#,
            ),
            ("space", "q", r#"{"id":"q","name":"Second","order":1}"#),
            ("space", "s", r#"{"id":"s","name":"Third","order":2}"#),
            (
                "folder",
                "r",
                r#"{"id":"r","spaceId":"p","style":{"label":"crowbar"}}"#,
            ),
            (
                "thread",
                "far",
                r#"{"thread":"far","spaceId":"q","title":"Remote talk"}"#,
            ),
        ]);
        state.add_host(remote);
        state.add_local(PendingRow {
            id: "new".into(),
            label: "New thread".into(),
            project: "p".into(),
            parent: String::new(),
            failure: None,
            operation: None,
        });
        state
    }

    #[test]
    fn every_space_of_every_host_has_its_rows_and_only_its_owner_the_pending_ones() {
        let spaces = of(&paired());
        let listed: Vec<Seen<'_>> = spaces
            .iter()
            .map(|space| {
                let labels = space.rows.iter().map(|row| row.label.as_str());
                let (host, project) = (&space.host.name, &space.project.name);
                (host.as_str(), project.as_str(), labels.collect())
            })
            .collect();
        let expected = CASES.map(|(host, project, rows)| (host, project, rows.to_vec()));
        assert_eq!(listed, expected);
    }
}
