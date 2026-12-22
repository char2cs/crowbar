use sidebar::RowId;

use crate::extensions::ActionTarget;
use crate::model::live::{Entities, PlanError, State};
use crate::model::sidebar::plan::mutation::edit::locate;
use crate::model::sidebar::reads::host_of;
use crate::model::sidebar::reads::owner_of::is_owned;
use crate::model::sidebar::rows::spaces::kind::Kind;
use crate::model::sidebar::rows::spaces::target::Target;

pub(crate) fn target_of(
    state: &State,
    row: &RowId,
) -> Result<(ActionTarget, String), PlanError> {
    let (target, host) = locate(state, row.as_str())?;
    Ok((ids_of(state, &target)?, host))
}

pub(crate) fn ids_of(
    state: &State,
    target: &Target,
) -> Result<ActionTarget, PlanError> {
    let slot = host_of(state, &target.project).ok_or(PlanError::SpaceNotLoaded)?;
    let (folder, thread) = match &target.kind {
        Kind::Folder => (Some(target.id.clone()), None),
        Kind::Chat => (
            keyed_folder(&state.intents.view(slot), &target.id),
            Some(target.id.clone()),
        ),
    };
    Ok(ActionTarget {
        space: Some(target.project.clone()),
        folder,
        thread,
    })
}

fn keyed_folder(
    store: &Entities,
    thread: &str,
) -> Option<String> {
    store
        .folders
        .values()
        .filter(|folder| folder.for_thread == thread && !folder.detached)
        .find(|folder| is_owned(folder))
        .map(|folder| folder.id.clone())
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;
    use crate::test_support::state;

    type Folder = (&'static str, bool);

    fn keyed((owner, detached): Folder) -> Option<String> {
        let (mut state, _) = state();
        let folder = json!({"id": "k", "spaceId": "p", "owner": owner, "forThread": "hc",
            "detached": detached});
        let folder = serde_json::from_value(folder).unwrap();
        state.hosts[0].store.folders.put("k", 1, folder);
        let (target, host) = target_of(&state, &RowId::from("hc")).unwrap();
        assert_eq!(
            (host.as_str(), target.thread.as_deref()),
            ("local", Some("hc"))
        );
        target.folder
    }

    const CASES: [(Folder, Option<&str>); 4] = [
        (("git", false), Some("k")),
        (("git", true), None),
        (("user", false), None),
        (("", false), None),
    ];

    #[test]
    fn a_thread_row_names_the_owned_folder_keyed_to_it() {
        for (folder, expected) in CASES {
            assert_eq!(keyed(folder).as_deref(), expected, "{folder:?}");
        }
    }
}
