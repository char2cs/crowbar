use serde::Deserialize;
use serde_json::Value;
use sidebar::RowId;

use crate::live::HostSlot;
use crate::live::Hub;
use crate::live::PlacementAnswer;
use crate::live::panel_loader::changes_reload;
use crate::live::{Outcome, OutcomeSink};
use crate::plan::Plan;
use crate::plan::after::After;

const FOLDER: &str = "folder";
const ID: &str = "id";
const TITLE: &str = "title";

fn named_folder(answer: &Value) -> Option<Outcome> {
    let folder = answer.get(FOLDER)?;
    let id = folder.get(ID)?.as_str()?;
    let name = folder.get(TITLE)?.as_str()?;
    Some(Outcome::NameRow {
        row: RowId::from(id),
        name: name.to_owned(),
    })
}

pub(super) async fn finish(
    hub: &Hub,
    (plan, answer): (&Plan, &Value),
    outcome: &OutcomeSink,
) {
    match plan.after.clone() {
        After::Nothing => {},
        After::OpenChat { chat, project } => outcome(Outcome::OpenChat { chat, project }),
        After::OpenDraft(draft) => outcome(Outcome::OpenDraft(draft)),
        After::ComposeChat(draft) => outcome(Outcome::ComposeChat(draft)),
        After::SelectProject(id) => hub.edit(|state| state.spaces.choose(&plan.host, &id)),
        After::ReloadChanges(workspace) => {
            changes_reload::reload(hub, (&plan.host, &workspace)).await;
        },
        After::NameFolder => named_folder(answer)
            .into_iter()
            .for_each(|named| outcome(named)),
        After::SettleName(row) => outcome(Outcome::NameAnswered { row, refusal: None }),
        After::Place(workspace) => place(hub, (&plan.host, &workspace), answer),
        After::AnnounceTaken(taken) => taken
            .announce(answer)
            .into_iter()
            .for_each(|named| outcome(named)),
    }
}

fn place(
    hub: &Hub,
    (host, workspace): (&str, &str),
    answer: &Value,
) {
    let Ok(placed) = PlacementAnswer::deserialize(answer) else {
        return tracing::warn!("a workspace placement answered an unreadable body");
    };
    let file = |slot: &mut HostSlot| placed.apply((workspace, &mut slot.store));
    hub.edit(|state| state.host_mut(host).map(file));
}

pub(super) fn fail(
    hub: &Hub,
    plan: &Plan,
    outcome: &OutcomeSink,
    reason: String,
) {
    if let Some(row) = &plan.pending {
        hub.edit(|state| state.fail_local(&row.id, &reason));
    }
    if let After::SettleName(row) = &plan.after {
        let row = row.clone();
        let refusal = Some(reason);
        return outcome(Outcome::NameAnswered { row, refusal });
    }
    let Some(title) = plan.failure.clone() else {
        return outcome(Outcome::Failed(reason));
    };
    let reason = plan.explained.clone().unwrap_or(reason);
    if let Some(lead) = &plan.alerting {
        let message = format!("{lead}: {reason}");
        return outcome(Outcome::Alert { title, message });
    }
    outcome(Outcome::Refused { title, reason });
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use daemonapi::Call;

    use super::*;
    use crate::plan::runner::run;
    use crate::plan::runner::tests::{pending, sink};
    use crate::test_support::state;

    async fn a_refusal_stays_on_the_pending_row_and_reaches_the_shell() {
        let (state, daemon) = state();
        daemon.answer(
            ("POST", "/v0/projects/p/home/chats"),
            409,
            r#"{"success":false,"error":"workspace is busy"}"#,
        );
        let hub = Hub::new(state, Arc::new(|| {}));
        let plan =
            Plan::of("local", vec![Call::post("/v0/projects/p/home/chats")]).showing(pending("n"));
        let (outcome, seen) = sink();
        run(&hub, plan, &outcome).await;
        assert_eq!(
            hub.read(|state| state.local_rows[0].failure.clone())
                .as_deref(),
            Some("workspace is busy")
        );
        assert_eq!(
            *seen.lock().unwrap(),
            [Outcome::Failed("workspace is busy".into())]
        );
    }

    async fn a_titled_command_fails_under_its_title_over_the_daemons_reason() {
        let (state, daemon) = state();
        daemon.answer(
            ("POST", "/v0/projects/p/home/chats"),
            409,
            r#"{"success":false,"error":"workspace is busy"}"#,
        );
        let hub = Hub::new(state, Arc::new(|| {}));
        let plan = Plan::of("local", vec![Call::post("/v0/projects/p/home/chats")])
            .failing_as(Some("New thread failed".into()));
        let (outcome, seen) = sink();
        run(&hub, plan, &outcome).await;
        let refused = Outcome::Refused {
            title: "New thread failed".into(),
            reason: "workspace is busy".into(),
        };
        assert_eq!(*seen.lock().unwrap(), [refused]);
        let explained = Plan::of("local", vec![Call::post("/v0/projects/p/home/chats")])
            .failing_as(Some("New thread failed".into()))
            .explaining("Try again.");
        run(&hub, explained, &outcome).await;
        let told = Outcome::Refused {
            title: "New thread failed".into(),
            reason: "Try again.".into(),
        };
        assert_eq!(
            seen.lock().unwrap()[1],
            told,
            "a set reason replaces the daemon's"
        );
    }

    async fn selecting_a_created_space_makes_it_active() {
        let (state, daemon) = state();
        daemon.ok("POST", "/v0/projects", "{}");
        let hub = Hub::new(state, Arc::new(|| {}));
        let plan = Plan::of("local", vec![Call::post("/v0/projects")])
            .then(After::SelectProject("q".into()));
        run(&hub, plan, &sink().0).await;
        assert_eq!(
            hub.read(|state| state.spaces.on("local").map(str::to_owned))
                .as_deref(),
            Some("q")
        );
    }

    async fn a_created_folder_opens_its_name_for_editing() {
        let (state, daemon) = state();
        let made = r#"{"folder":{"id":"nf","title":"New folder"},"shifted":[]}"#;
        daemon.ok("POST", "/v0/projects/p/home/chats/folders", made);
        let hub = Hub::new(state, Arc::new(|| {}));
        let call = Call::post("/v0/projects/p/home/chats/folders");
        let plan = Plan::of("local", vec![call]).then(After::NameFolder);
        let (outcome, seen) = sink();
        run(&hub, plan, &outcome).await;
        let named = Outcome::NameRow {
            row: RowId::from("nf"),
            name: "New folder".into(),
        };
        assert_eq!(*seen.lock().unwrap(), [named]);
    }

    const NOT_A_BRANCH: &str =
        r#"{"success":false,"error":"\"bad..name\" is not a valid branch name"}"#;

    async fn a_branch_name_closes_its_input_when_taken_and_keeps_it_over_a_refusal() {
        let (state, daemon) = state();
        let plan = crate::plan::create::make_branch(&state, ("t", "bad..name")).unwrap();
        let path = plan.calls[0].path.clone();
        daemon.answer(("POST", &path), 400, NOT_A_BRANCH);
        let hub = Hub::new(state, Arc::new(|| {}));
        let (outcome, seen) = sink();
        run(&hub, plan.clone(), &outcome).await;
        daemon.ok("POST", &path, "{}");
        run(&hub, plan, &outcome).await;
        let refused = Outcome::NameAnswered {
            row: RowId::from("t"),
            refusal: Some(r#""bad..name" is not a valid branch name"#.into()),
        };
        let taken = Outcome::NameAnswered {
            row: RowId::from("t"),
            refusal: None,
        };
        assert_eq!(*seen.lock().unwrap(), [refused, taken]);
    }

    type Case = fn() -> std::pin::Pin<Box<dyn Future<Output = ()>>>;

    const CASES: [Case; 5] = [
        || Box::pin(a_branch_name_closes_its_input_when_taken_and_keeps_it_over_a_refusal()),
        || Box::pin(a_refusal_stays_on_the_pending_row_and_reaches_the_shell()),
        || Box::pin(a_titled_command_fails_under_its_title_over_the_daemons_reason()),
        || Box::pin(selecting_a_created_space_makes_it_active()),
        || Box::pin(a_created_folder_opens_its_name_for_editing()),
    ];

    async fn run_all() {
        for case in CASES {
            case().await;
        }
    }

    #[tokio::test]
    async fn every_run_ends_with_the_outcome_its_command_says() {
        run_all().await;
    }
}
