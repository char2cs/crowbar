use sidebar::ProjectId;

use crate::model::live::{Entities, HostSlot, ProjectRecord, State};

pub(crate) fn sorted_projects(store: &Entities) -> Vec<&ProjectRecord> {
    let mut records: Vec<_> = store.projects.values().collect();
    records.sort_by(|a, b| (a.order, &a.id).cmp(&(b.order, &b.id)));
    records
}

pub(crate) fn slot_of<'a>(
    state: &'a State,
    host: &str,
) -> Option<&'a HostSlot> {
    state.hosts.iter().find(|slot| slot.spec.id == host)
}

pub(crate) fn shown(state: &State) -> Option<&HostSlot> {
    let visited = state.visiting.as_deref();
    let visited = visited.and_then(|project| host_of(state, project));
    visited.or_else(|| chosen_host(state))
}

fn chosen_host(state: &State) -> Option<&HostSlot> {
    let selected = state.spaces.host();
    selected
        .and_then(|id| state.hosts.iter().find(|slot| slot.spec.id == id))
        .or_else(|| state.hosts.first())
}

pub(crate) fn host_of<'a>(
    state: &'a State,
    project: &str,
) -> Option<&'a HostSlot> {
    state
        .hosts
        .iter()
        .find(|slot| slot.store.projects.get(project).is_some())
}

pub(crate) fn visited(state: &State) -> Option<ProjectId> {
    let project = state.visiting.as_deref()?;
    host_of(state, project).map(|_| ProjectId::from(project))
}

pub(crate) fn active_project(state: &State) -> Option<ProjectId> {
    visited(state).or_else(|| chosen_project(state))
}

pub(crate) fn chosen_project(state: &State) -> Option<ProjectId> {
    let slot = chosen_host(state)?;
    let store = &slot.store;
    let wanted = state.spaces.on(&slot.spec.id);
    let chosen = wanted.and_then(|id| store.projects.get(id));
    let chosen = chosen.or_else(|| sorted_projects(store).first().copied());
    chosen.map(|record| ProjectId::from(record.id.as_str()))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::sidebar::reads::projects;
    use crate::test_support::{state, store_of};

    fn choose_only(
        state: &mut State,
        chosen: Option<&str>,
    ) {
        state.spaces.forget("local");
        let Some(space) = chosen else {
            return;
        };
        state.spaces.choose("local", space);
    }

    fn the_active_space_is_the_chosen_one_or_else_the_first_listed(state: &mut State) {
        let early = r#"{"t":"entity","scope":"spaces","kind":"project","id":"z","v":9,"data":{"id":"z","name":"Z","order":-1}}"#;
        state.apply("local", daemonapi::Frame::decode(early).unwrap());
        let cases = [(None, "z"), (Some("p"), "p"), (Some("gone"), "z")];
        for (chosen, active) in cases {
            choose_only(state, chosen);
            assert_eq!(
                active_project(state),
                Some(ProjectId::from(active)),
                "{chosen:?}"
            );
            assert_eq!(projects(state)[0].id, ProjectId::from("z"), "listing order");
        }
    }

    #[test]
    fn the_shown_space_is_the_visited_one_or_else_the_chosen_one() {
        let (mut state, _) = state();
        the_active_space_is_the_chosen_one_or_else_the_first_listed(&mut state);
        state.visiting = Some("p".into());
        assert_eq!(active_project(&state), Some(ProjectId::from("p")));
        assert_eq!(chosen_project(&state), Some(ProjectId::from("z")));
    }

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
