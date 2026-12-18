use sidebar::ProjectId;

use crate::footer::Mode;
use crate::model::live::DraftThread;
use crate::model::live::PlanError;
use crate::model::live::State;
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::mutation::create::{host_id, parent_thread};
use crate::model::sidebar::reads::host_of;
use crate::model::sidebar::rows::spaces::target::resolve;

pub(crate) fn home(
    state: &State,
    project: &ProjectId,
    id: &str,
) -> Result<Plan, PlanError> {
    let (host, draft) = home_draft(state, project, id)?;
    Ok(Plan::of(host, Vec::new()).then(After::OpenDraft(draft)))
}

pub(crate) fn home_draft<'a>(
    state: &'a State,
    project: &ProjectId,
    id: &str,
) -> Result<(&'a str, DraftThread), PlanError> {
    let slot = host_of(state, project.as_str()).ok_or(PlanError::SpaceNotLoaded)?;
    let draft = DraftThread {
        id: DraftThread::minted(id),
        space: project.as_str().to_owned(),
        folder: String::new(),
        parent: String::new(),
        mode: Mode::New,
    };
    Ok((&slot.spec.id, draft))
}

pub(crate) fn or_thread(
    state: &State,
    row: &str,
    id: &str,
) -> Result<Plan, PlanError> {
    let target = resolve(state, row).ok_or(PlanError::RowNotLoaded)?;
    let draft = DraftThread {
        id: DraftThread::minted(id),
        space: target.project.clone(),
        folder: target.folder.clone(),
        parent: parent_thread(&target),
        mode: Mode::New,
    };
    Ok(Plan::of(&host_id(state, &target)?, Vec::new()).then(After::OpenDraft(draft)))
}

#[cfg(test)]
mod tests {
    use sidebar::ProjectId;

    use super::*;
    use crate::test_support::state;

    fn drafted(plan: &Plan) -> DraftThread {
        assert!(plan.calls.is_empty(), "nothing is sent: {:?}", plan.calls);
        assert!(
            plan.pending.is_none() && !plan.needs_provider,
            "no row, no agent"
        );
        let After::OpenDraft(draft) = plan.after.clone() else {
            panic!("a draft opens: {:?}", plan.after);
        };
        assert_eq!(draft.id, "draft-u1");
        draft
    }

    #[test]
    fn a_home_draft_is_at_the_space_level_with_no_parent_thread() {
        let (state, _) = state();
        let draft = drafted(&home(&state, &ProjectId::from("p"), "u1").unwrap());
        assert_eq!(
            (draft.space, draft.folder, draft.parent, draft.mode),
            ("p".into(), String::new(), String::new(), Mode::New)
        );
    }

    #[test]
    fn a_draft_from_a_row_names_its_folder_and_the_thread_it_was_pressed_on() {
        let (state, _) = state();
        let cases = [("bo", "b", "bo"), ("t", "b", "t"), ("f", "f", "")];
        for (row, folder, parent) in cases {
            let draft = drafted(&or_thread(&state, row, "u1").unwrap());
            assert_eq!(
                (draft.space, draft.folder, draft.parent),
                ("p".into(), folder.into(), parent.into()),
                "{row}"
            );
        }
    }
}
