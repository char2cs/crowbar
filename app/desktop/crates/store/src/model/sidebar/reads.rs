pub(crate) mod chat;
pub(crate) mod file;
pub(crate) mod owner_of;
mod panels;
pub(crate) mod project;
pub(crate) mod space_icons;
mod tree_rows;

pub(crate) use project::selection::{
    active_project, chosen_project, host_of, shown, slot_of, visited,
};

pub(crate) use project::space_theme::space_theme;
pub(crate) use tree_rows::recorded_rows;

pub(crate) use panels::{panel_context, panels};
pub(crate) use project::listing::{host_of_slot, projects, projects_among, projects_on};

use sidebar::{
    DropMode, DropModes, FileRow, Focus, MoveTarget, Notice, ProjectId, ProjectTree, Reach, Row,
    RowId, RowKind, RowTree, ScopeSync,
};

use crate::model::live::{Entities, Follower, HostSlot, LinkState, State};
use crate::model::sidebar::reads::file::{file_rows, files};
use crate::model::sidebar::reads::owner_of::{folder_of, lacks_checkout};
use crate::model::sidebar::rows::spaces::held_actions;
use crate::model::sidebar::rows::spaces::space_operation;

pub(crate) fn sync_on(
    state: &State,
    host: &str,
) -> ScopeSync {
    if slot_of(state, host).is_some_and(holds_every_tree) {
        return ScopeSync::Ready;
    }
    ScopeSync::Pending
}

fn holds_every_tree(slot: &HostSlot) -> bool {
    let store = &slot.store;
    let mut spaces = store.spaces.values();
    store.synced() && spaces.all(|space| store.tree_landed(&space.id))
}

fn sync_of(
    slot: &HostSlot,
    project: &str,
) -> ScopeSync {
    let refused = slot.store.unread().iter().any(|owner| owner == project);
    if refused || slot.store.tree_landed(project) {
        return ScopeSync::Ready;
    }
    ScopeSync::Pending
}

fn reach_of(slot: &HostSlot) -> Reach {
    if matches!(slot.link, LinkState::Down | LinkState::Unpaired) {
        return Reach::Unreachable;
    }
    Reach::Reachable
}

pub(crate) fn has_no_turn(
    state: &State,
    thread: &str,
) -> Option<bool> {
    let slots = state.hosts.iter();
    let mut views = slots.map(|slot| state.intents.view(slot));
    views.find_map(|view| view.threads.get(thread)?.has_no_turn())
}

pub(crate) fn tree(
    state: &State,
    project: &ProjectId,
) -> ProjectTree {
    let Some(slot) = host_of(state, project.as_str()) else {
        return ProjectTree::default();
    };
    let store = state.intents.view(slot);
    let mut rows = tree_rows::drawn(state, (slot, project));
    let actions: Vec<_> = state
        .intents
        .actions()
        .filter_map(|(host, action)| (host == slot.spec.id).then_some(action))
        .collect();
    held_actions::mark(&mut rows, &actions);
    space_operation::offer_dismissals(state, &mut rows);
    ProjectTree {
        rows,
        notice: notice(slot, project.as_str()),
        operation: space_operation::of(&store, project.as_str())
            .or_else(|| held_actions::header(&actions, project.as_str())),
        reach: reach_of(slot),
        sync: sync_of(slot, project.as_str()),
    }
}

fn notice(
    slot: &HostSlot,
    project: &str,
) -> Option<Notice> {
    let unread = slot.store.unread();
    unread
        .iter()
        .any(|owner| owner == project)
        .then_some(Notice::Project)
}

pub(crate) fn focus(
    state: &State,
    follower: Follower,
) -> Focus {
    state
        .panels
        .chat_of(follower)
        .map_or(Focus::Nothing, |chat| files::focus_of(state, chat))
}

pub(crate) fn move_targets(
    state: &State,
    row: &RowId,
) -> Vec<MoveTarget> {
    let Some(project) = active_project(state) else {
        return Vec::new();
    };
    let Some(slot) = host_of(state, project.as_str()) else {
        return Vec::new();
    };
    let store = state.intents.view(slot);
    let rows = tree(state, &project).rows;
    let Some(at) = rows.iter().position(|candidate| &candidate.id == row) else {
        return Vec::new();
    };
    let nesting = RowTree::new(&rows);
    let held_by = nesting.parent(at);
    let space = held_by
        .filter(|_| DropModes::reaches_the_top(&rows, at))
        .and_then(|_| store.spaces.get(project.as_str()));
    let space = space.map(|space| MoveTarget {
        id: RowId::from(project.as_str()),
        label: space.name.clone(),
        kind: RowKind::Folder,
    });
    let within = rows
        .iter()
        .enumerate()
        .filter(|(index, _)| Some(*index) != held_by)
        .filter(|(_, candidate)| candidate.kind == RowKind::Folder || candidate.owner.is_some())
        .filter(|(index, _)| DropModes::allowed(&rows, at, *index).contains(DropMode::Into))
        .filter(|(_, candidate)| !lacks_checkout(&store, candidate.id.as_str()))
        .map(|(index, candidate)| MoveTarget {
            id: candidate.id.clone(),
            label: path_to(&store, &rows, index),
            kind: candidate.kind,
        });
    space.into_iter().chain(within).collect()
}

fn path_to(
    store: &Entities,
    rows: &[Row],
    index: usize,
) -> String {
    let nesting = RowTree::new(rows);
    let chain = std::iter::successors(Some(index), |at| nesting.parent(*at));
    let mut names: Vec<&str> = chain
        .filter_map(|at| rows.get(at))
        .map(|row| name_of(store, row))
        .collect();
    names.reverse();
    names.join(" / ")
}

fn name_of<'a>(
    store: &'a Entities,
    row: &'a Row,
) -> &'a str {
    let folder = folder_of(store, row.id.as_str());
    let named = folder.map(|folder| folder.style.label.as_str());
    named
        .filter(|label| !label.is_empty())
        .unwrap_or(&row.label)
}

pub(crate) fn files(
    state: &State,
    follower: Follower,
) -> Vec<FileRow> {
    let (Some(panel), Some(following)) = (
        state.panels.panel(follower),
        state.panels.following(follower),
    ) else {
        return Vec::new();
    };
    file_rows::of(
        (
            panel,
            &following.expansions,
            files::followed_thread(state, follower),
        ),
        files::followed_decorations(state, follower),
    )
}

#[cfg(test)]
mod tests {
    use sidebar::{Focus, ProjectId, Reach, ScopeSync};

    use super::*;
    use crate::model::live::LinkState;
    use crate::model::live::PendingRow;
    use crate::test_support::state;

    type Check = fn(&mut State);

    fn synced_host_lists_spaces(state: &mut State) {
        assert_eq!(sync_on(state, "local"), ScopeSync::Ready);
        assert_eq!(projects(state).len(), 1);
        assert_eq!(active_project(state), Some(ProjectId::from("p")));
    }

    fn tree_reach_follows_the_stream(state: &mut State) {
        assert_eq!(tree(state, &ProjectId::from("p")).reach, Reach::Reachable);
        state.hosts[0].link = LinkState::Down;
        assert_eq!(tree(state, &ProjectId::from("p")).reach, Reach::Unreachable);
    }

    fn space_frame(id: &str) -> daemonapi::Frame {
        let data = serde_json::json!({"id": id, "name": id});
        daemonapi::Frame::Entity {
            scope: "spaces".into(),
            kind: "space".into(),
            id: id.into(),
            v: 1,
            data: Some(data),
            gone: false,
        }
    }

    fn a_tree_is_pending_until_its_own_landed_unless_its_space_was_refused(state: &mut State) {
        let sync = |state: &State, space: &str| tree(state, &ProjectId::from(space)).sync;
        state.apply("local", space_frame("q"));
        assert_eq!(
            sync(state, "p"),
            ScopeSync::Ready,
            "another space does not wait"
        );
        assert_eq!(sync(state, "q"), ScopeSync::Pending);
        state.apply(
            "local",
            daemonapi::Frame::Synced {
                scope: "spaces".into(),
                unread: vec!["q".into()],
            },
        );
        assert_eq!(sync(state, "q"), ScopeSync::Ready);
    }

    fn a_chat_decides_focus(state: &mut State) {
        let main = Follower::MAIN;
        assert_eq!(focus(state, main), Focus::Nothing);
        state.panels.follow(main, Some("t".into()));
        assert_eq!(focus(state, main), Focus::Workspace);
        let window = state.panels.add();
        assert_eq!(focus(state, window), Focus::Nothing, "each its own");
        state.panels.follow(window, Some("hc".into()));
        assert_eq!(focus(state, window), Focus::Workspace);
        assert_eq!(focus(state, main), Focus::Workspace);
    }

    fn offered(
        state: &State,
        row: &str,
    ) -> Vec<(String, String)> {
        move_targets(state, &RowId::from(row))
            .into_iter()
            .map(|target| (target.id.as_str().to_owned(), target.label))
            .collect()
    }

    fn named(pairs: &[(&str, &str)]) -> Vec<(String, String)> {
        pairs
            .iter()
            .map(|(id, label)| ((*id).to_owned(), (*label).to_owned()))
            .collect()
    }

    fn move_targets_are_the_places_the_row_can_go_named_by_their_path(state: &mut State) {
        let space = ("p", "Demo");
        let repo = ("rdo", "crowbar");
        let stuff = ("f", "crowbar / Stuff");
        assert_eq!(offered(state, "t"), named(&[space, repo, stuff]));
        assert_eq!(offered(state, "f"), named(&[]), "feat has no checkout");
        let checked_out = r#"{"t":"entity","scope":"space:p","kind":"folder","id":"b","v":2,"data":{"id":"b","spaceId":"p","parentId":"r","owner":"git","path":"/w","forThread":"bo","style":{"titleFrom":"thread","label":"feat"}}}"#;
        state.apply("local", daemonapi::Frame::decode(checked_out).unwrap());
        let branch = ("bo", "crowbar / feat");
        assert_eq!(offered(state, "t"), named(&[space, repo, stuff]));
        assert_eq!(offered(state, "f"), named(&[]), "a user folder stays");
        let home = r#"{"t":"entity","scope":"space:p","kind":"thread","id":"here","v":1,"data":{"thread":"here","spaceId":"p","folderId":"r"}}"#;
        state.apply("local", daemonapi::Frame::decode(home).unwrap());
        assert_eq!(offered(state, "here"), named(&[space, stuff, branch]));
        let anywhere = named(&[repo, stuff, branch]);
        assert_eq!(offered(state, "hc"), anywhere, "a plain thread");
        let plain = r#"{"t":"entity","scope":"space:p","kind":"folder","id":"g","v":1,"data":{"id":"g","spaceId":"p","style":{"label":"Plans"}}}"#;
        let summer = r#"{"t":"entity","scope":"space:p","kind":"folder","id":"h","v":1,"data":{"id":"h","spaceId":"p","parentId":"g","style":{"label":"Summer"}}}"#;
        for folder in [plain, summer] {
            state.apply("local", daemonapi::Frame::decode(folder).unwrap());
        }
        assert_eq!(offered(state, "h"), named(&[space]), "a folder");
        assert_eq!(offered(state, "g"), named(&[]), "it is there already");
    }

    async fn targets_while_git_is_off(row: &str) -> Vec<String> {
        let (state, _) = crate::test_support::rigs::modal_rig::rig("disabled:stopped", None)
            .await
            .unwrap();
        let mut state = state;
        let top = r#"{"t":"entity","scope":"space:p","kind":"folder","id":"g","v":1,"data":{"id":"g","spaceId":"p","style":{"label":"Top"}}}"#;
        state.apply("local", daemonapi::Frame::decode(top).unwrap());
        let targets = move_targets(&state, &RowId::from(row));
        targets
            .iter()
            .map(|target| target.id.as_str().to_owned())
            .collect()
    }

    #[tokio::test]
    async fn an_extension_that_is_off_takes_no_row_and_its_folders_stay_put() {
        let thread = targets_while_git_is_off("hc").await;
        assert_eq!(
            thread,
            ["g"],
            "no folder of an off extension, nor one inside it"
        );
        let folder = targets_while_git_is_off("rdo").await;
        assert_eq!(folder, Vec::<String>::new(), "its folder stays put");
        let inside = targets_while_git_is_off("bo").await;
        assert_eq!(
            inside,
            Vec::<String>::new(),
            "its worktree's thread row stays put"
        );
        let users = targets_while_git_is_off("f").await;
        assert_eq!(
            users,
            Vec::<String>::new(),
            "a user's folder inside one stays"
        );
    }

    fn an_unsynced_store_is_pending(state: &mut State) {
        state.hosts[0].store = Entities::default();
        assert_eq!(sync_on(state, "local"), ScopeSync::Pending);
        assert_eq!(projects(state).len(), 0);
    }

    fn a_home_thread_being_made_shows_only_in_its_own_space(state: &mut State) {
        let other = r#"{"t":"entity","scope":"spaces","kind":"space","id":"z","v":9,"data":{"id":"z","name":"Z","order":1}}"#;
        state.apply("local", daemonapi::Frame::decode(other).unwrap());
        let own = ProjectId::from("p");
        let plan = crate::model::sidebar::plan::mutation::create::home_thread(
            state,
            &own,
            "n",
            crate::model::live::Surface::Default,
        );
        state.add_local(plan.unwrap().pending.unwrap());
        let listed = ["p", "z"].map(|space| {
            let rows = tree(state, &ProjectId::from(space)).rows;
            rows.iter().any(|row| row.id == RowId::from("n"))
        });
        assert_eq!(listed, [true, false]);
    }

    fn create_of(
        state: &mut State,
        thread: &str,
    ) {
        let frame = format!(
            r#"{{"t":"entity","scope":"operations","kind":"operation","id":"op-{thread}","v":1,"data":{{"id":"op-{thread}","kind":"thread.create","state":"running","spaceId":"p","folderId":"f","threadId":"{thread}","label":"New chat"}}}}"#
        );
        state.apply("local", daemonapi::Frame::decode(&frame).unwrap());
        state.add_local(PendingRow {
            id: thread.into(),
            label: "New thread".into(),
            project: "p".into(),
            parent: String::new(),
            failure: None,
            operation: None,
        });
    }

    type Drawn = (u8, String, Option<String>);

    fn drawn_as(
        state: &State,
        thread: &str,
    ) -> Vec<Drawn> {
        tree(state, &ProjectId::from("p"))
            .rows
            .into_iter()
            .filter(|row| row.id == RowId::from(thread))
            .map(|row| (row.depth, row.label, row.operation.map(|op| op.label)))
            .collect()
    }

    fn a_thread_being_created_is_one_row_wearing_the_daemons_operation(state: &mut State) {
        create_of(state, "new");
        create_of(state, "hc");
        let preparing = Some("Preparing…".to_owned());
        assert_eq!(
            drawn_as(state, "new"),
            [(2, "New chat".to_owned(), preparing.clone())],
            "no record yet: at its folder, under its label"
        );
        assert_eq!(drawn_as(state, "hc"), [(0, "Hello".to_owned(), preparing)]);
    }

    fn a_host_is_ready_once_every_space_tree_has_landed_and_stays_so(state: &mut State) {
        let listed =
            r#"{"t":"entity","scope":"spaces","kind":"space","id":"z","v":9,"data":{"id":"z"}}"#;
        state.apply("local", daemonapi::Frame::decode(listed).unwrap());
        assert_eq!(sync_on(state, "local"), ScopeSync::Pending);
        let landed = r#"{"t":"synced","scope":"space:z"}"#;
        state.apply("local", daemonapi::Frame::decode(landed).unwrap());
        assert_eq!(sync_on(state, "local"), ScopeSync::Ready);
        state.lose_snapshot("local");
        assert_eq!(sync_on(state, "local"), ScopeSync::Ready, "a lost link");
    }

    fn mark_on(path: &str) -> serde_json::Value {
        let badge =
            serde_json::json!({"text": "M", "tone": "warning", "lead": false, "compact": false});
        serde_json::json!({
            "owner": "git",
            "targetKind": "file",
            "targetId": path,
            "surface": "row.badges",
            "items": [{"kind": "badge", "data": badge}],
        })
    }

    fn files_are_marked_by_the_absolute_path_the_engine_stores(state: &mut State) {
        state.panels.follow(Follower::MAIN, Some("hc".into()));
        let listed = [("src", "directory"), ("a.txt", "file")];
        let listed = listed.map(|(path, kind)| crate::model::live::FileEntry {
            name: path.into(),
            path: path.into(),
            kind: kind.into(),
        });
        crate::test_support::edit_chat(state, "hc", |panel| panel.list("", listed.into()));
        let marks = ["/home/demo/src", "/home/demo/a.txt"].map(mark_on);
        let snapshot = serde_json::json!({"revision": 1, "entries": marks});
        state.hosts[0].slots.open_space("p");
        state.hosts[0]
            .slots
            .load("p", serde_json::from_value(snapshot).unwrap());
        let marked: Vec<usize> = files(state, Follower::MAIN)
            .iter()
            .map(|row| row.badges.len())
            .collect();
        assert_eq!(marked, [1, 1], "the directory and the file");
    }

    const CASES: [Check; 10] = [
        files_are_marked_by_the_absolute_path_the_engine_stores,
        a_tree_is_pending_until_its_own_landed_unless_its_space_was_refused,
        a_host_is_ready_once_every_space_tree_has_landed_and_stays_so,
        a_thread_being_created_is_one_row_wearing_the_daemons_operation,
        a_home_thread_being_made_shows_only_in_its_own_space,
        synced_host_lists_spaces,
        tree_reach_follows_the_stream,
        a_chat_decides_focus,
        move_targets_are_the_places_the_row_can_go_named_by_their_path,
        an_unsynced_store_is_pending,
    ];

    #[test]
    fn every_read_answers_from_the_state() {
        for check in CASES {
            let (mut state, _) = state();
            check(&mut state);
        }
    }
}
