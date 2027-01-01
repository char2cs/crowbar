use sidebar::{ProjectId, Row};

use crate::model::live::{Entities, HostSlot, State};
use crate::model::sidebar::reads::project::selection::host_of;
use crate::model::sidebar::rows::appearance::decor::Decor;
use crate::model::sidebar::rows::spaces::space_rows::Held;
use crate::model::sidebar::rows::spaces::{pending, space_rows};

type Draw = fn(&Entities, Held<'_>, &Decor<'_>) -> Vec<Row>;

pub(super) fn drawn(
    state: &State,
    at: (&HostSlot, &ProjectId),
) -> Vec<Row> {
    rows_by(state, at, space_rows::of)
}

pub(crate) fn recorded_rows(
    state: &State,
    project: &ProjectId,
) -> Vec<Row> {
    let slot = host_of(state, project.as_str());
    slot.map_or_default(|slot| rows_by(state, (slot, project), space_rows::recorded))
}

fn rows_by(
    state: &State,
    (slot, project): (&HostSlot, &ProjectId),
    draw: Draw,
) -> Vec<Row> {
    let store = state.intents.view(slot);
    let pending = pending::drawn(&store, &state.local_rows);
    draw(
        &store,
        (&pending, &state.intents.placings(&slot.spec.id)),
        &Decor::of(slot, project.as_str(), &state.icons),
    )
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;
    use serde_json::json;

    use super::*;
    use crate::test_support::state;

    #[test]
    fn a_waiting_thread_is_drawn_where_it_goes_and_recorded_where_it_is() {
        let (mut state, _) = state();
        let data = json!({"thread": "t", "spaceId": "p", "movingTo": {"folderId": "f"}});
        state.apply(
            "local",
            Frame::Entity {
                scope: "space:p".into(),
                kind: "thread".into(),
                id: "t".into(),
                v: 2,
                data: Some(data),
                gone: false,
            },
        );
        let project = ProjectId::from("p");
        let slot = host_of(&state, "p").expect("a host");
        let depth = |rows: Vec<Row>| {
            let row = rows.into_iter().find(|row| row.id.as_str() == "t");
            row.map(|row| row.depth)
        };
        assert_eq!(depth(recorded_rows(&state, &project)), Some(0));
        assert!(depth(drawn(&state, (slot, &project))) > Some(0));
    }
}
