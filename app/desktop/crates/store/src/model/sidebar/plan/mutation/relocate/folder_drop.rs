use daemonapi::{Call, Route};
use serde_json::{Map, Value, json};
use sidebar::Row;

use crate::model::live::{Entities, FolderRecord, Intent, Placing, PlanError, State};
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::mutation::relocate::dropped::Dropped;
use crate::model::sidebar::plan::mutation::relocate::slot::Slot;
use crate::model::sidebar::reads::host_of;

pub(super) fn plan(
    state: &State,
    dropped: &Dropped<'_>,
    slot: &Slot,
) -> Option<Result<Plan, PlanError>> {
    let held = host_of(state, dropped.project.as_str())?;
    let store = state.intents.view(held);
    let folder = folder_of(&store, dropped.row)?;
    let mut body = Map::new();
    body.insert("order".into(), json!(slot.index));
    let mut parent = folder.parent_id.clone();
    if slot.parent != slot.from {
        parent = parent_id(&store, dropped.rows, &slot.parent);
        body.insert("parentId".into(), Value::String(parent.clone()));
    }
    let path = Route::folder(dropped.project.as_str(), &folder.id);
    let call = Call::patch(path).json(Value::Object(body));
    let placing = Placing {
        row: dropped.row.to_owned(),
        under: slot.parent.clone(),
        parent,
        index: slot.index,
    };
    let intent = Intent::FolderPlaced {
        folder: folder.id.clone(),
        placing,
    };
    Some(Ok(Plan::of(&held.spec.id, vec![call]).intending(intent)))
}

fn folder_of<'a>(
    store: &'a Entities,
    row: &str,
) -> Option<&'a FolderRecord> {
    store.folders.get(row).or_else(|| {
        store
            .folders
            .values()
            .find(|folder| !folder.detached && folder.for_thread == row)
    })
}

fn parent_id(
    store: &Entities,
    rows: &[Row],
    container: &str,
) -> String {
    if !rows.iter().any(|row| row.id.as_str() == container) {
        return String::new();
    }
    folder_of(store, container).map_or_else(|| container.to_owned(), |folder| folder.id.clone())
}

#[cfg(test)]
mod tests {
    use crate::model::live::Follower;
    use daemonapi::Frame;
    use serde_json::json;
    use sidebar::DropMode;

    use sidebar::{Command, RowId};
    use std::sync::{Arc, Mutex};

    use crate::model::live::{Hub, Outcome, OutcomeSink, State};
    use crate::model::sidebar::plan::execution::planner::plan;
    use crate::model::sidebar::plan::execution::runner::run;
    use crate::model::sidebar::plan::mutation::relocate::drop_row;
    use crate::test_support::{FakeDaemon, FakeFiles, local, quiet, slot_on};

    const WORKTREE: &str = "/v1/spaces/p/folders/wt";
    const SIBLING: &str = "/v1/spaces/p/folders/other";
    const NOTES: &str = "/v1/spaces/p/folders/notes";

    fn entity(
        scope: &str,
        (kind, id): (&str, &str),
        data: serde_json::Value,
    ) -> Frame {
        Frame::Entity {
            scope: scope.into(),
            kind: kind.into(),
            id: id.into(),
            v: 1,
            data: Some(data),
            gone: false,
        }
    }

    fn folder_frames() -> Vec<Frame> {
        let folder = |id: &str, data: serde_json::Value| entity("space:p", ("folder", id), data);
        let git = |id: &str, extra: serde_json::Value| {
            let mut data = json!({"id": id, "spaceId": "p", "owner": "git"});
            data.as_object_mut()
                .unwrap()
                .extend(extra.as_object().unwrap().clone());
            folder(id, data)
        };
        vec![
            git("repo", json!({"forThread": "main"})),
            git("wt", json!({"parentId": "repo", "forThread": "owner"})),
            git("other", json!({"parentId": "repo", "order": 1})),
            folder(
                "notes",
                json!({"id": "notes", "spaceId": "p", "order": 5, "style": {"label": "Notes"}}),
            ),
        ]
    }

    fn thread_frames() -> Vec<Frame> {
        let held = |id: &str, folder: &str| {
            entity(
                "space:p",
                ("thread", id),
                json!({"thread": id, "spaceId": "p", "folderId": folder}),
            )
        };
        vec![held("main", "repo"), held("owner", "wt")]
    }

    fn space() -> (State, Arc<FakeDaemon>) {
        let spec = crate::model::live::HostSpec {
            id: "local".into(),
            name: "This computer".into(),
            endpoint: None,
        };
        let daemon = FakeDaemon::shared();
        let client = daemonapi::Client::new(Arc::<FakeDaemon>::clone(&daemon), local());
        let mut state = State::new(vec![slot_on(spec, client)]);
        let project = entity("spaces", ("space", "p"), json!({"id": "p", "name": "Demo"}));
        let synced = Frame::Synced {
            scope: "space:p".into(),
            unread: Vec::new(),
        };
        let tree = folder_frames().into_iter().chain(thread_frames());
        for frame in [project].into_iter().chain(tree).chain([synced]) {
            state.apply("local", frame);
        }
        (state, daemon)
    }

    fn sent(
        state: &State,
        (row, target): (&str, &str),
        mode: DropMode,
    ) -> (String, serde_json::Value) {
        let plan = drop_row(state, (row, target), mode).unwrap();
        let call = &plan.calls[0];
        (call.path.clone(), call.body.clone().unwrap_or_default())
    }

    #[test]
    fn a_drop_onto_another_folder_posts_the_folder_move_with_the_drop_index() {
        let (state, _) = space();
        let cases = [
            (
                ("notes", "owner"),
                DropMode::Into,
                NOTES,
                json!({"order": 0, "parentId": "wt"}),
            ),
            (
                ("owner", "notes"),
                DropMode::Into,
                WORKTREE,
                json!({"order": 0, "parentId": "notes"}),
            ),
            (
                ("owner", "other"),
                DropMode::After,
                WORKTREE,
                json!({"order": 1}),
            ),
            (
                ("other", "owner"),
                DropMode::Before,
                SIBLING,
                json!({"order": 0}),
            ),
        ];
        for (pair, mode, path, body) in cases {
            assert_eq!(sent(&state, pair, mode), (path.to_owned(), body));
        }
    }

    #[test]
    fn a_row_dropped_inside_itself_is_left_to_the_engine_to_refuse() {
        let (state, _) = space();
        let (path, body) = sent(&state, ("main", "owner"), DropMode::Into);
        assert_eq!(path, "/v1/spaces/p/folders/repo");
        assert_eq!(body, json!({"order": 0, "parentId": "wt"}));
    }

    fn refusal(
        code: &str,
        message: &str,
    ) -> String {
        json!({"success": false, "error": message, "code": code}).to_string()
    }

    async fn refused_with((code, message): (&str, &str)) -> (Vec<Outcome>, Option<String>) {
        let (state, daemon) = space();
        daemon.answer(("PATCH", WORKTREE), 409, &refusal(code, message));
        let drop = Command::Drop {
            row: RowId::from("owner"),
            target: RowId::from("notes"),
            mode: DropMode::Into,
        };
        let plan = plan((&state, &FakeFiles::default()), Follower::MAIN, &drop).unwrap();
        let hub = Hub::new(state, quiet());
        let heard = Arc::new(Mutex::new(Vec::new()));
        let keep = Arc::clone(&heard);
        let outcome: OutcomeSink = Arc::new(move |outcome| keep.lock().unwrap().push(outcome));
        run(&hub, plan, &outcome).await;
        let folder = |state: &State| {
            state.hosts[0]
                .store
                .folders
                .get("wt")
                .map(|f| f.parent_id.clone())
        };
        let heard = heard.lock().unwrap().clone();
        (heard, hub.read(folder))
    }

    async fn assert_refused(
        code: &str,
        message: &str,
    ) {
        let (heard, parent) = refused_with((code, message)).await;
        let refused = Outcome::Refused {
            title: "Move".into(),
            reason: message.into(),
        };
        assert_eq!(heard, [refused]);
        assert_eq!(parent.as_deref(), Some("repo"));
    }

    #[tokio::test]
    async fn an_owners_constraint_returns_the_row_with_its_reason() {
        assert_refused("tree_cross_context", "Git: a row stays in its repository").await;
    }

    #[tokio::test]
    async fn a_cycle_returns_the_row_with_its_reason() {
        assert_refused("tree_cycle", "A row can't be moved inside itself").await;
    }

    #[tokio::test]
    async fn a_working_subtree_returns_the_row_with_its_reason() {
        assert_refused(
            "tree_subtree_working",
            "A chat in here is still working; stop it first",
        )
        .await;
    }

    #[tokio::test]
    async fn a_row_that_cannot_hold_another_returns_it_with_the_reason() {
        assert_refused("tree_not_a_container", "That row can't hold this one").await;
    }
}
