use daemonapi::Call;
use sidebar::{RowId, RunningAgent};

use crate::model::live::HostSlot;
use crate::model::live::PlanError;
use crate::model::live::State;
use crate::model::live::ThreadRecord;
use crate::model::sidebar::plan::Plan;

const UNTITLED: &str = "Untitled chat";

pub(crate) fn kill(
    state: &State,
    row: &RowId,
) -> Result<Plan, PlanError> {
    let chat = row.as_str();
    let (slot, record) = state
        .hosts
        .iter()
        .find_map(|slot| slot.store.threads.get(chat).map(|record| (slot, record)))
        .ok_or(PlanError::ChatNotLoaded)?;
    let call = Call::post(format!(
        "{}/kill",
        daemonapi::Route::thread(&record.space_id, chat)
    ));
    Ok(Plan::of(&slot.spec.id, vec![call]))
}

fn agent_of(
    slot: &HostSlot,
    chat: &ThreadRecord,
) -> RunningAgent {
    let title = Some(chat.title.as_str())
        .filter(|title| !title.is_empty())
        .unwrap_or(UNTITLED);
    RunningAgent {
        row: RowId::from(chat.thread.as_str()),
        title: title.to_owned(),
        viewers: slot
            .store
            .presence
            .get(&chat.thread)
            .map_or(0, |seen| seen.viewers),
    }
}

pub(crate) fn running(state: &State) -> Vec<RunningAgent> {
    state
        .hosts
        .iter()
        .flat_map(|slot| {
            slot.store
                .threads
                .values()
                .filter(|chat| !chat.live_runner_id.is_empty())
                .map(|chat| agent_of(slot, chat))
        })
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    #[test]
    fn a_chat_with_a_runner_is_listed_and_killed_through_its_route() {
        let (mut state, _) = state();
        let before = running(&state).len();
        let mut chat = state.hosts[0].store.threads.get("hc").unwrap().clone();
        chat.live_runner_id = "runner".into();
        state.hosts[0].store.threads.put("hc", 99, chat);
        let agents = running(&state);
        assert_eq!(agents.len(), before + 1);
        assert!(
            agents
                .iter()
                .any(|agent| agent.row.as_str() == "hc" && agent.viewers == 0)
        );
        let plan = kill(&state, &RowId::from("hc")).unwrap();
        assert_eq!(plan.calls[0].path, "/v1/spaces/p/threads/hc/kill");
        assert!(kill(&state, &RowId::from("gone")).is_err());
    }
}
