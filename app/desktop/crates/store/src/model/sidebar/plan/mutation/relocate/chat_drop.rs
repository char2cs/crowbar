use daemonapi::{Call, Route};
use serde_json::json;

use crate::model::live::{Entities, Intent, Placing, PlanError, State};
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::mutation::relocate::slot::Slot;
use crate::model::sidebar::reads::host_of;
use crate::model::sidebar::reads::owner_of::{folder_of, lacks_checkout};
use crate::model::sidebar::rows::spaces::target::Target;

pub(super) fn plan(
    state: &State,
    moved: &Target,
    slot: &Slot,
) -> Result<Plan, PlanError> {
    let held = host_of(state, &moved.project).ok_or(PlanError::SpaceNotLoaded)?;
    let thread = moved.chat()?;
    let view = state.intents.view(held);
    let placing = placing(&view, thread, slot);
    let body = json!({
        "parentId": slot.parent,
        "index": slot.index,
        "following": placing.following,
        "requestId": daemonapi::Uuid::random().to_string(),
    });
    let enters = slot.parent != slot.from;
    if enters && lacks_checkout(&view, &slot.parent) {
        return Err(PlanError::ForkNotCheckedOut);
    }
    let path = format!("{}/placement", Route::thread(&moved.project, thread));
    let intent = Intent::ThreadPlaced {
        thread: thread.to_owned(),
        placing,
    };
    Ok(Plan::of(&held.spec.id, vec![Call::patch(path).json(body)]).intending(intent))
}

fn placing(
    view: &Entities,
    thread: &str,
    slot: &Slot,
) -> Placing {
    let kept = |row: &String| folder_of(view, row).map_or_else(|| row.clone(), |at| at.id.clone());
    Placing {
        row: thread.to_owned(),
        under: slot.parent.clone(),
        parent: slot.parent.clone(),
        index: slot.index,
        following: slot.following.iter().map(kept).collect(),
    }
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;

    use super::*;
    use crate::model::sidebar::rows::spaces::target::resolve;
    use crate::test_support::state;

    fn record(
        state: &mut State,
        (kind, id, data): (&str, &str, serde_json::Value),
    ) {
        state.apply(
            "local",
            Frame::Entity {
                scope: "space:p".into(),
                kind: kind.into(),
                id: id.into(),
                v: 1,
                data: Some(data),
                gone: false,
            },
        );
    }

    fn with_branches(state: &mut State) {
        let branches = [
            (
                "folder",
                "repo",
                json!({"id": "repo", "spaceId": "p", "owner": "git", "path": "/r"}),
            ),
            (
                "folder",
                "held",
                json!({"id": "held", "spaceId": "p", "parentId": "repo", "owner": "git", "forThread": "draft"}),
            ),
            (
                "folder",
                "under",
                json!({"id": "under", "spaceId": "p", "parentId": "held", "owner": "user"}),
            ),
            (
                "folder",
                "open",
                json!({"id": "open", "spaceId": "p", "parentId": "repo", "owner": "git", "path": "/w"}),
            ),
            (
                "thread",
                "draft",
                json!({"thread": "draft", "spaceId": "p", "folderId": "held"}),
            ),
        ];
        for branch in branches {
            record(state, branch);
        }
    }

    fn entered(
        (state, moved): (&State, &Target),
        parent: &str,
    ) -> Result<Plan, String> {
        let slot = Slot {
            parent: parent.into(),
            from: "bo".into(),
            index: 0,
            following: Vec::new(),
        };
        plan(state, moved, &slot).map_err(|error| error.to_string())
    }

    #[test]
    fn a_thread_is_not_moved_into_a_branch_that_is_not_checked_out() {
        let (mut state, _) = state();
        with_branches(&mut state);
        let moved = resolve(&state, "t").unwrap();
        let into = |parent: &str| entered((&state, &moved), parent);
        let refused = "That branch hasn't been checked out yet — try again once it has";
        for parent in ["draft", "held", "under"] {
            assert_eq!(into(parent).err().as_deref(), Some(refused), "{parent}");
        }
        for parent in ["open", "repo", ""] {
            assert!(into(parent).is_ok(), "{parent}");
        }
    }

    #[test]
    fn a_thread_drop_patches_its_placement_in_its_space() {
        let (mut state, _) = state();
        with_branches(&mut state);
        let moved = resolve(&state, "t").unwrap();
        let slot = Slot {
            parent: "f".into(),
            from: String::new(),
            index: 2,
            following: vec!["bo".into(), "draft".into()],
        };
        let plan = plan(&state, &moved, &slot).unwrap();
        let call = &plan.calls[0];
        assert_eq!(call.path, "/v1/spaces/p/threads/t/placement");
        let body = call.body.clone().unwrap();
        assert_eq!(
            (&body["parentId"], &body["index"]),
            (&json!("f"), &json!(2))
        );
        let following = json!(["b", "held"]);
        assert_eq!(body["following"], following, "a branch is its folder");
        assert!(body["requestId"].as_str().is_some_and(|id| !id.is_empty()));
    }
}
