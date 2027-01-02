use daemonapi::{Call, Route};
use serde_json::{Map, Value, json};
use sidebar::{Row, RowKind};

use crate::model::live::{Entities, Intent, Placing, PlanError, State};
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::mutation::relocate::dropped::Dropped;
use crate::model::sidebar::plan::mutation::relocate::slot::Slot;
use crate::model::sidebar::reads::host_of;
use crate::model::sidebar::reads::owner_of::folder_of;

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
    let mut parent = folder.row_parent(&store).to_owned();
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

fn parent_id(
    store: &Entities,
    rows: &[Row],
    container: &str,
) -> String {
    let Some(holder) = rows.iter().find(|row| row.id.as_str() == container) else {
        return String::new();
    };
    let folder = folder_of(store, container).filter(|_| holder.kind == RowKind::Folder);
    folder.map_or_else(|| container.to_owned(), |folder| folder.id.clone())
}

#[cfg(test)]
mod tests {
    use crate::model::live::Follower;
    use daemonapi::Frame;
    use serde_json::json;
    use sidebar::DropMode;

    use sidebar::{Command, DropModes, RowId};
    use std::sync::{Arc, Mutex};

    use crate::model::live::Intent;
    use crate::model::live::{Hub, Outcome, OutcomeSink, State};
    use crate::model::sidebar::plan::execution::planner::plan;
    use crate::model::sidebar::plan::execution::runner::run;
    use crate::model::sidebar::plan::mutation::relocate::drop_row;
    use crate::model::sidebar::reads::{active_project, tree};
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
            git(
                "wt2",
                json!({"parentId": "repo", "forThread": "peer", "order": 3}),
            ),
            git(
                "dev",
                json!({"parentId": "repo", "forThread": "lead", "order": 4,
                    "style": {"titleFrom": "label", "label": "dev"}}),
            ),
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
        let plain = entity(
            "space:p",
            ("thread", "plain"),
            json!({"thread": "plain", "spaceId": "p", "folderId": "repo", "order": 2}),
        );
        vec![
            held("main", "repo"),
            held("owner", "wt"),
            held("peer", "wt2"),
            held("lead", "dev"),
            plain,
        ]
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

    type Dropping = (
        (&'static str, &'static str),
        DropMode,
        &'static str,
        (u8, Option<&'static str>),
    );

    const DROPS: [Dropping; 7] = [
        (
            ("notes", "owner"),
            DropMode::Into,
            NOTES,
            (0, Some("owner")),
        ),
        (
            ("owner", "plain"),
            DropMode::Into,
            WORKTREE,
            (0, Some("plain")),
        ),
        (
            ("owner", "peer"),
            DropMode::Into,
            WORKTREE,
            (0, Some("peer")),
        ),
        (
            ("owner", "lead"),
            DropMode::Into,
            WORKTREE,
            (0, Some("dev")),
        ),
        (
            ("owner", "notes"),
            DropMode::Into,
            WORKTREE,
            (0, Some("notes")),
        ),
        (("owner", "other"), DropMode::After, WORKTREE, (1, None)),
        (("other", "owner"), DropMode::Before, SIBLING, (0, None)),
    ];

    fn patch(
        order: u8,
        parent: Option<&str>,
    ) -> serde_json::Value {
        let mut body = json!({"order": order});
        if let Some(parent) = parent {
            body["parentId"] = json!(parent);
        }
        body
    }

    #[test]
    fn a_drop_onto_another_folder_posts_the_folder_move_with_the_drop_index() {
        let (state, _) = space();
        for (pair, mode, path, (order, parent)) in DROPS {
            let wanted = (path.to_owned(), patch(order, parent));
            assert_eq!(sent(&state, pair, mode), wanted, "{pair:?}");
        }
    }

    #[test]
    fn a_row_dropped_inside_itself_is_left_to_the_engine_to_refuse() {
        let (state, _) = space();
        let (path, body) = sent(&state, ("main", "owner"), DropMode::Into);
        assert_eq!(path, "/v1/spaces/p/folders/repo");
        assert_eq!(body, json!({"order": 0, "parentId": "owner"}));
    }

    fn lines(state: &State) -> Vec<(String, u8)> {
        let project = active_project(state).expect("a space");
        let rows = tree(state, &project).rows;
        rows.iter()
            .map(|row| (row.id.as_str().to_owned(), row.depth))
            .collect()
    }

    fn newer(
        kind: &str,
        id: &str,
        data: serde_json::Value,
    ) -> Frame {
        Frame::Entity {
            scope: "space:p".into(),
            kind: kind.into(),
            id: id.into(),
            v: 2,
            data: Some(data),
            gone: false,
        }
    }

    fn told(
        (parent, parent_thread): (&str, &str),
        row_order: i64,
    ) -> [Frame; 2] {
        let folder = json!({"id": "wt", "spaceId": "p", "owner": "git", "forThread": "owner",
            "parentId": parent, "parentThreadId": parent_thread, "order": row_order});
        let thread = json!({"thread": "owner", "spaceId": "p", "folderId": "wt",
            "parentThreadId": parent_thread});
        [
            newer("folder", "wt", folder),
            newer("thread", "owner", thread),
        ]
    }

    fn shown_at_once((target, parent, parent_thread): (&str, &str, &str)) {
        let (mut state, _) = space();
        let plan = drop_row(&state, ("owner", target), DropMode::Into).unwrap();
        let store = state.hosts[0].store.clone();
        let intent = plan.intent.expect("a placed folder");
        let ticket = state.intents.hold(("local", intent), &store);
        let dropped = lines(&state);
        let at = dropped.iter().position(|(id, _)| id == target).unwrap();
        let below = ("owner".to_owned(), dropped[at].1 + 1);
        assert_eq!(dropped.get(at + 1), Some(&below), "{target}");
        state.intents.answer(ticket);
        assert_eq!(lines(&state), dropped, "answered: {target}");
        for frame in told((parent, parent_thread), 0) {
            state.apply("local", frame);
            assert_eq!(lines(&state), dropped, "told: {target}");
        }
        assert_eq!(state.intents.placings("local").len(), 0, "{target}");
    }

    #[test]
    fn a_dropped_worktree_row_is_drawn_at_once_where_the_daemon_will_report_it() {
        let cases = [
            ("plain", "repo", "plain"),
            ("peer", "wt2", "peer"),
            ("lead", "dev", ""),
        ];
        for case in cases {
            shown_at_once(case);
        }
    }

    fn inside(
        (kind, id): (&str, &str),
        at: (&str, &str, i64),
    ) -> Frame {
        let (folder, parent_thread, order) = at;
        let data = json!({"id": id, "thread": id, "spaceId": "p", "parentId": folder,
            "folderId": folder, "parentThreadId": parent_thread, "order": order,
            "style": {"label": id}});
        newer(kind, id, data)
    }

    #[test]
    fn a_drop_among_both_kinds_below_a_worktree_row_ends_where_it_was_drawn() {
        let (mut state, _) = space();
        for frame in [
            inside(("thread", "hung"), ("wt", "owner", 0)),
            inside(("folder", "drawer"), ("wt", "", 1)),
        ] {
            state.apply("local", frame);
        }
        let before = lines(&state);
        let plan = drop_row(&state, ("notes", "drawer"), DropMode::Before).unwrap();
        let body = plan.calls[0].body.clone();
        assert_eq!(body, Some(json!({"order": 1, "parentId": "owner"})));
        let store = state.hosts[0].store.clone();
        let ticket = state.intents.hold(("local", plan.intent.unwrap()), &store);
        let dropped = lines(&state);
        assert_ne!(dropped, before);
        state.intents.answer(ticket);
        for frame in [
            inside(("folder", "drawer"), ("wt", "", 2)),
            inside(("folder", "notes"), ("wt", "", 1)),
        ] {
            state.apply("local", frame);
            assert_eq!(lines(&state), dropped);
        }
        assert_eq!(state.intents.placings("local").len(), 0);
    }

    #[test]
    fn a_parent_thread_is_not_offered_a_drop_into_its_git_thread() {
        let (mut state, _) = space();
        for frame in told(("repo", "plain"), 0) {
            state.apply("local", frame);
        }
        let project = active_project(&state).expect("a space");
        let rows = tree(&state, &project).rows;
        let at = |id: &str| rows.iter().position(|row| row.id.as_str() == id).unwrap();
        let modes = DropModes::allowed(&rows, at("plain"), at("owner"));
        assert_eq!(modes, DropModes::NONE);
    }

    #[test]
    fn a_reorder_below_a_thread_keeps_the_row_under_that_thread() {
        let (mut state, _) = space();
        let [folder, thread] = told(("repo", "plain"), 0);
        let beside = newer(
            "thread",
            "later",
            json!({"thread": "later", "spaceId": "p", "folderId": "repo",
                "parentThreadId": "plain", "order": 1}),
        );
        for frame in [folder, thread, beside] {
            state.apply("local", frame);
        }
        let plan = drop_row(&state, ("owner", "later"), DropMode::After).unwrap();
        let placing = plan.intent.as_ref().and_then(Intent::placing).unwrap();
        assert_eq!(placing.parent, "plain");
        assert_eq!(plan.calls[0].body, Some(json!({"order": 1})));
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
