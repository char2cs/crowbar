pub(crate) mod chat_glyph;
mod chat_mark;
mod file_rows;
pub(crate) mod files;
mod listing;
mod merge;
mod merge_inputs;
pub(crate) mod read_only;
pub(crate) mod search_rows;
mod selection;
pub(crate) mod space_icons;

pub(crate) use selection::{active_project, chosen_project, host_of, shown, visited};

pub(crate) use files::followed_workspace;
pub(crate) use listing::{
    host_of_slot, project_of, projects, projects_among, projects_on, sorted_projects,
};
pub(crate) use merge::{merge_box, strategy_wire};

use sidebar::{
    Changes, FileRow, Focus, MoveTarget, Notice, ProjectId, ProjectTree, Reach, RowKind, ScopeSync,
};

use crate::live::{Follower, HostSlot, LinkState, State};
use crate::rows::{pending as pending_rows, project as project_rows};

pub(crate) fn sync_on(
    state: &State,
    host: &str,
) -> ScopeSync {
    if slot_of(state, host).is_some_and(|slot| slot.store.synced()) {
        return ScopeSync::Ready;
    }
    ScopeSync::Pending
}

fn reach_of(slot: &HostSlot) -> Reach {
    if slot.link == LinkState::Down {
        return Reach::Unreachable;
    }
    Reach::Reachable
}

fn slot_of<'a>(
    state: &'a State,
    host: &str,
) -> Option<&'a HostSlot> {
    state.hosts.iter().find(|slot| slot.spec.id == host)
}

pub(crate) fn tree(
    state: &State,
    project: &ProjectId,
) -> ProjectTree {
    let Some(slot) = host_of(state, project.as_str()) else {
        return ProjectTree::default();
    };
    let mut pending = pending_rows::of(&slot.store);
    pending.extend(state.local_rows.iter().cloned());
    ProjectTree {
        rows: project_rows::of(&slot.store, project.as_str(), &pending, &state.icons),
        notice: notice(slot, project.as_str()),
        reach: reach_of(slot),
    }
}

fn notice(
    slot: &HostSlot,
    project: &str,
) -> Option<Notice> {
    let unread = slot.store.unread();
    if unread.iter().any(|owner| owner == project) {
        return Some(Notice::Project);
    }
    slot.store
        .repos
        .values()
        .find(|repo| repo.project_id == project && unread.contains(&repo.id))
        .map(|repo| Notice::Repo(repo.name.clone()))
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
    row: &sidebar::RowId,
) -> Vec<MoveTarget> {
    let Some(project) = active_project(state) else {
        return Vec::new();
    };
    let rows = tree(state, &project).rows;
    let Some(at) = rows.iter().position(|candidate| &candidate.id == row) else {
        return Vec::new();
    };
    let depth = rows.get(at).map_or(0, |moved| moved.depth);
    let inside = rows
        .iter()
        .skip(at + 1)
        .take_while(|below| below.depth > depth)
        .count();
    rows.iter()
        .enumerate()
        .filter(|(index, _)| *index < at || *index > at + inside)
        .filter(|(_, candidate)| matches!(candidate.kind, RowKind::Folder | RowKind::Branch))
        .map(|(_, candidate)| MoveTarget {
            id: candidate.id.clone(),
            label: candidate.label.clone(),
            kind: candidate.kind,
        })
        .collect()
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
    let workspace = files::followed_workspace_id(state, follower);
    file_rows::of(panel, (&following.expansions, workspace))
}

pub(crate) fn changes(
    state: &State,
    follower: Follower,
) -> Changes {
    let panel = state.panels.panel(follower);
    let mut changes = panel.map_or_default(|panel| panel.changes.clone());
    changes.threads = panel.map_or_default(|panel| panel.open_threads.by_file());
    let workspace = followed_workspace(state, follower);
    let chat = state.panels.chat_of(follower);
    let viewed_in = chat.and_then(|chat| files::workspace_of_chat(state, chat));
    changes.viewed = viewed_in.map_or_default(|workspace| state.viewed.of(&workspace));
    changes.parent = workspace.and_then(|workspace| merge::parent_branch(state, workspace));
    let named = workspace.map(|workspace| workspace.branch.clone());
    changes.branch = named
        .filter(|branch| !branch.is_empty())
        .unwrap_or(changes.branch);
    changes
}

#[cfg(test)]
mod tests {
    use sidebar::{Focus, ProjectId, Reach, RowId, ScopeSync};

    use super::*;
    use crate::live::Entities;
    use crate::live::LinkState;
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

    fn a_chat_decides_focus(state: &mut State) {
        let main = Follower::MAIN;
        assert_eq!(focus(state, main), Focus::Nothing);
        state.panels.follow(main, Some("t".into()));
        assert_eq!(focus(state, main), Focus::Repository);
        let window = state.panels.add();
        state.panels.follow(window, Some("hc".into()));
        assert_eq!(focus(state, window), Focus::Workspace);
        assert_eq!(focus(state, main), Focus::Repository, "each its own");
    }

    fn move_targets_are_the_other_rows(state: &mut State) {
        let targets = move_targets(state, &RowId::from("t"));
        let ids: Vec<&str> = targets.iter().map(|target| target.id.as_str()).collect();
        assert!(ids.contains(&"f") && ids.contains(&"bo"));
        assert!(!ids.contains(&"t"));
    }

    fn an_unsynced_store_is_pending(state: &mut State) {
        state.hosts[0].store = Entities::default();
        assert_eq!(sync_on(state, "local"), ScopeSync::Pending);
        assert_eq!(projects(state).len(), 0);
    }

    fn the_pill_names_the_workspace_branch_before_git_answers(state: &mut State) {
        state.panels.follow(Follower::MAIN, Some("rdo".into()));
        assert_eq!(changes(state, Follower::MAIN).branch, "main");
    }

    fn a_branch_with_summary_files_is_not_empty_though_its_record_counts_none(state: &mut State) {
        state.panels.follow(Follower::MAIN, Some("bo".into()));
        let summary = vec![sidebar::ChangedFile {
            path: "src/pricing.ts".into(),
            status: sidebar::GitStatus::Modified,
            added: 16,
            deleted: 2,
            ..sidebar::ChangedFile::default()
        }];
        if let Some(panel) = state.panels.chat_mut("bo") {
            panel.change((Changes::default(), summary));
        }
        let reason = merge_box(state, Follower::MAIN).and_then(|card| card.blocked);
        assert_eq!(
            reason.as_deref(),
            Some("This branch has no parent to merge into."),
            "the summary's files make the branch non-empty"
        );
    }

    fn a_home_thread_being_made_shows_only_in_its_own_space(state: &mut State) {
        let other = r#"{"t":"entity","scope":"projects","kind":"project","id":"z","v":9,"data":{"id":"z","name":"Z","order":1}}"#;
        state.apply("local", daemonapi::Frame::decode(other).unwrap());
        let own = ProjectId::from("p");
        let plan =
            crate::plan::create::home_thread(state, &own, "n", crate::live::Surface::Default);
        state.add_local(plan.unwrap().pending.unwrap());
        let listed = ["p", "z"].map(|space| {
            let rows = tree(state, &ProjectId::from(space)).rows;
            rows.iter().any(|row| row.id == RowId::from("n"))
        });
        assert_eq!(listed, [true, false]);
    }

    const CASES: [Check; 8] = [
        a_home_thread_being_made_shows_only_in_its_own_space,
        synced_host_lists_spaces,
        tree_reach_follows_the_stream,
        a_chat_decides_focus,
        move_targets_are_the_other_rows,
        an_unsynced_store_is_pending,
        the_pill_names_the_workspace_branch_before_git_answers,
        a_branch_with_summary_files_is_not_empty_though_its_record_counts_none,
    ];

    #[test]
    fn every_read_answers_from_the_state() {
        for check in CASES {
            let (mut state, _) = state();
            check(&mut state);
        }
    }
}
