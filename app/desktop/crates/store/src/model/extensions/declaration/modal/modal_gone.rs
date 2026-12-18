use crate::extensions::declaration::views::row::Row;
use crate::extensions::runtime::lifecycle::state::run_state::RunState;
use crate::model::live::State;
use crate::model::live::{HostSlot, LinkState};

pub(crate) fn reason(
    state: &State,
    (host, extension): (&str, &str),
) -> Option<String> {
    let Some(slot) = state.hosts.iter().find(|slot| slot.spec.id == host) else {
        return Some("its host was removed".to_owned());
    };
    if matches!(slot.link, LinkState::Down | LinkState::UpdateRequired) {
        return Some(format!("{} disconnected", slot.spec.name));
    }
    extension_reason(slot, extension)
}

fn extension_reason(
    slot: &HostSlot,
    extension: &str,
) -> Option<String> {
    let rows = slot.extensions.rows();
    let Some(row) = rows.iter().find(|row| row.id == extension) else {
        return Some(format!("{extension} was uninstalled"));
    };
    stopped(row).map(|state| format!("{} {state}", row.name))
}

fn stopped(row: &Row) -> Option<&'static str> {
    if !row.enabled() {
        return Some("was turned off");
    }
    match row.state {
        RunState::Running | RunState::Idle | RunState::Unknown => None,
        RunState::Off => Some("is off"),
        RunState::Crashed | RunState::Backoff => Some("crashed"),
        RunState::NeedsNewerCrowbar => Some("needs a newer Crowbar"),
        RunState::QueueFailed => Some("could not be started"),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::extensions::test_support::modal_rig::rig;

    type Case<'a> = (&'a str, &'a str, Option<&'a str>);

    async fn reasons(cases: &[Case<'_>]) -> Vec<Option<String>> {
        let mut found = Vec::new();
        for (run, desired, _) in cases {
            let (state, _) = rig(&format!("{desired}:{run}"), None).await.unwrap();
            found.push(reason(&state, ("local", "git")));
        }
        found
    }

    #[tokio::test]
    async fn a_modal_stays_while_its_extension_runs_and_goes_for_each_way_it_stops() {
        let cases = [
            ("running", "enabled", None),
            ("idle", "enabled", None),
            ("off", "enabled", Some("Git is off")),
            ("running", "disabled", Some("Git was turned off")),
            ("crashed", "enabled", Some("Git crashed")),
            ("backoff", "enabled", Some("Git crashed")),
            ("queue-failed", "enabled", Some("Git could not be started")),
        ];
        let wanted: Vec<_> = cases.iter().map(|case| case.2).collect();
        let wanted: Vec<_> = wanted
            .into_iter()
            .map(|reason| reason.map(str::to_owned))
            .collect();
        assert_eq!(reasons(&cases).await, wanted);
    }

    #[tokio::test]
    async fn an_uninstalled_extension_a_downed_host_and_a_removed_host_close_the_modal() {
        let (mut state, _) = rig("enabled:running", None).await.unwrap();
        assert_eq!(
            reason(&state, ("local", "gone")).as_deref(),
            Some("gone was uninstalled")
        );
        state.link("local", LinkState::Down);
        assert_eq!(
            reason(&state, ("local", "git")).as_deref(),
            Some("L disconnected")
        );
        state.remove_host("local");
        assert_eq!(
            reason(&state, ("local", "git")).as_deref(),
            Some("its host was removed")
        );
    }
}
