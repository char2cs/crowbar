use daemonapi::Call;
use sidebar::ProjectId;

use crate::model::live::Follower;
use crate::model::live::PlanError;
use crate::model::live::State;
use crate::model::live::Surface;
use crate::model::sidebar::plan::Plan;
use crate::model::sidebar::plan::execution::outcome::after::After;
use crate::model::sidebar::plan::mutation::create::thread_body;
use crate::model::sidebar::reads::host_of;

pub(crate) fn plan(
    (state, follower): (&State, Follower),
    project: &ProjectId,
    id: &str,
) -> Result<Plan, PlanError> {
    let slot = host_of(state, project.as_str()).ok_or(PlanError::SpaceNotLoaded)?;
    let folder = focused_folder((state, follower), project.as_str()).unwrap_or_default();
    let body = thread_body(id, (&folder, ""), Surface::Default);
    let path = daemonapi::Route::threads(project.as_str());
    Ok(Plan::of(&slot.spec.id, vec![Call::post(path).json(body)])
        .then(After::open_chat(id, project.as_str()))
        .with_provider())
}

fn focused_folder(
    (state, follower): (&State, Follower),
    project: &str,
) -> Option<String> {
    let chat = state.panels.chat_of(follower)?;
    let slot = host_of(state, project)?;
    let record = slot.store.threads.get(chat)?;
    (record.space_id == project).then(|| record.folder_id.clone())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    fn posted(plan: &Plan) -> (String, String) {
        let call = &plan.calls[0];
        let body = call.body.as_ref().unwrap();
        assert_eq!(body["parentThreadId"], "", "unplaced under any thread");
        assert_eq!(
            plan.after,
            After::open_chat(body["id"].as_str().unwrap(), "p")
        );
        assert!(plan.pending.is_none(), "no operation row, as develop");
        (
            call.path.as_str().to_owned(),
            body["folder"].as_str().unwrap().into(),
        )
    }

    #[test]
    fn the_chord_makes_its_thread_in_the_focused_chats_folder_else_at_the_space_level() {
        let (mut state, _) = state();
        let main = Follower::MAIN;
        let home = posted(&plan((&state, main), &ProjectId::from("p"), "n1").unwrap());
        assert_eq!(home, ("/v1/spaces/p/threads".into(), String::new()));
        state.panels.follow(main, Some("bo".into()));
        let focused = posted(&plan((&state, main), &ProjectId::from("p"), "n2").unwrap());
        assert_eq!(focused, ("/v1/spaces/p/threads".into(), "b".into()));
    }
}
