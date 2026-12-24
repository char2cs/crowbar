use daemonapi::{Call, Route};
use serde_json::json;

use crate::model::live::{Entities, Intent, Placing, PlanError, State};
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::mutation::relocate::slot::Slot;
use crate::model::sidebar::reads::host_of;
use crate::model::sidebar::reads::owner_of::nearest;
use crate::model::sidebar::rows::spaces::target::Target;

pub(super) fn plan(
    state: &State,
    moved: &Target,
    slot: &Slot,
) -> Result<Plan, PlanError> {
    let held = host_of(state, &moved.project).ok_or(PlanError::SpaceNotLoaded)?;
    let body = json!({
        "parentId": slot.parent,
        "index": slot.index,
        "requestId": daemonapi::Uuid::random().to_string(),
    });
    let thread = moved.chat()?;
    let enters = slot.parent != slot.from;
    if enters && lacks_checkout(&state.intents.view(held), &slot.parent) {
        return Err(PlanError::ForkNotCheckedOut);
    }
    let path = format!("{}/placement", Route::thread(&moved.project, thread));
    let placing = Placing {
        row: thread.to_owned(),
        under: slot.parent.clone(),
        parent: slot.parent.clone(),
        index: slot.index,
    };
    let intent = Intent::ThreadPlaced {
        thread: thread.to_owned(),
        placing,
    };
    Ok(Plan::of(&held.spec.id, vec![Call::patch(path).json(body)]).intending(intent))
}

fn lacks_checkout(
    store: &Entities,
    container: &str,
) -> bool {
    let thread = store.threads.get(container);
    let folder = thread.map_or(container, |thread| thread.folder_id.as_str());
    nearest(store, folder).is_some_and(|owned| {
        let is_branch = !owned.parent_id.is_empty();
        is_branch && owned.path.is_empty()
    })
}

#[cfg(test)]
mod tests {
    use daemonapi::Frame;

    use super::*;
    use crate::model::sidebar::rows::spaces::target::resolve;
    use crate::test_support::state;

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
        for (kind, id, data) in branches {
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
    }

    #[test]
    fn a_thread_is_not_moved_into_a_branch_that_is_not_checked_out() {
        let (mut state, _) = state();
        with_branches(&mut state);
        let moved = resolve(&state, "t").unwrap();
        let into = |parent: &str| {
            let slot = Slot {
                parent: parent.into(),
                from: "bo".into(),
                index: 0,
            };
            plan(&state, &moved, &slot).map_err(|error| error.to_string())
        };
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
        let (state, _) = state();
        let moved = resolve(&state, "t").unwrap();
        let slot = Slot {
            parent: "f".into(),
            from: String::new(),
            index: 2,
        };
        let plan = plan(&state, &moved, &slot).unwrap();
        let call = &plan.calls[0];
        assert_eq!(call.path, "/v1/spaces/p/threads/t/placement");
        let body = call.body.clone().unwrap();
        assert_eq!(
            (&body["parentId"], &body["index"]),
            (&json!("f"), &json!(2))
        );
        assert!(body["requestId"].as_str().is_some_and(|id| !id.is_empty()));
    }
}
