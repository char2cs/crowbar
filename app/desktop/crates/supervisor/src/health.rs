mod progress;
use progress::announced;
use progress::health_event;
use progress::migration_progress;
mod halt;
use halt::attempt;
pub(crate) use halt::halt_detail;
use halt::halted_step;
pub(crate) mod client;
mod probe;
#[cfg(test)]
mod test_support;

pub use client::fetch;
pub(crate) use client::{SocketDial, get};
pub use halt_detail::HaltDetail;
pub use halted_step::HaltedStep;
pub use migration_progress::MigrationProgress;
pub(crate) use probe::{Probe, probe_ready};

use std::path::Path;

use serde_json::Value;

use crate::config::Timings;
use crate::error::Error;
use crate::health::announced::Announced;
use crate::health::attempt::Attempt;
use crate::health::client::Dial;
use crate::health::health_event::HealthEvent;

const HEALTH_BODY_LIMIT: usize = 1024 * 1024;
const HEALTH_TARGET: &str = "/v1/health";

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Health {
    Ready { pid: Option<u32> },
    Migrating { progress: Option<MigrationProgress> },
    Halted(HaltDetail),
}

#[must_use]
pub(crate) fn parse_health(body: &[u8]) -> Health {
    let data = serde_json::from_slice::<Value>(body)
        .ok()
        .and_then(|v| v.get("data").cloned());
    let field = |name: &str| data.as_ref().and_then(|d| d.get(name));
    match field("status").and_then(Value::as_str) {
        Some("migrating") => Health::Migrating {
            progress: field("detail").and_then(MigrationProgress::parse),
        },
        Some("halted") => Health::Halted(HaltDetail::parse(field("detail"))),
        _ => Health::Ready {
            pid: field("pid")
                .and_then(Value::as_u64)
                .and_then(|pid| u32::try_from(pid).ok())
                .filter(|pid| *pid > 0),
        },
    }
}

pub(crate) async fn check_health<D: Dial>(dial: &D) -> Result<Health, Error> {
    get(dial, HEALTH_TARGET, HEALTH_BODY_LIMIT)
        .await
        .map(|body| parse_health(&body))
}

pub(crate) async fn wait_for_health(
    socket: &Path,
    timings: &Timings,
    on_migrating: impl FnMut(Option<&MigrationProgress>) + Send,
) -> Result<Option<u32>, Error> {
    wait_with(&SocketDial::new(socket), timings, on_migrating).await
}

pub(crate) async fn wait_with<D: Dial>(
    dial: &D,
    timings: &Timings,
    mut on_migrating: impl FnMut(Option<&MigrationProgress>) + Send,
) -> Result<Option<u32>, Error> {
    let attempts = timings.health_attempts;
    let mut failed = 0;
    let mut announce = Announced::default();
    loop {
        tokio::time::sleep(timings.health_poll).await;
        match attempt(dial, timings, &mut announce, &mut on_migrating).await {
            Attempt::Served(pid) => return Ok(pid),
            Attempt::Refused(error) => return Err(error),
            Attempt::Waiting => {},
            Attempt::Failed if failed + 1 >= attempts => return Err(Error::GaveUp(attempts)),
            Attempt::Failed => failed += 1,
        }
    }
}

async fn attempt<D: Dial>(
    dial: &D,
    timings: &Timings,
    announce: &mut Announced,
    on_migrating: &mut impl FnMut(Option<&MigrationProgress>),
) -> Attempt {
    match tokio::time::timeout(timings.health_probe_timeout, check_health(dial)).await {
        Ok(Ok(Health::Ready { pid })) => Attempt::Served(pid),
        Ok(Ok(Health::Halted(detail))) => Attempt::Refused(Error::Halted(detail)),
        Ok(Ok(Health::Migrating { progress })) => {
            announce.report(progress, on_migrating);
            Attempt::Waiting
        },
        Ok(Err(Error::UpdateRequired)) => Attempt::Refused(Error::UpdateRequired),
        Ok(Err(error)) => {
            crate::journal_sink::emit(&HealthEvent::Unreadable { error: &error });
            Attempt::Failed
        },
        Err(elapsed) => {
            let after = timings.health_probe_timeout;
            crate::journal_sink::emit(&HealthEvent::Unanswered { after, elapsed });
            Attempt::Failed
        },
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;
    use crate::test_support::fake_daemon::FakeDaemon;

    use crate::health::test_support::{HALTED, MIGRATING, OK};

    const HALT_MESSAGE: &str =
        "this home is at layout 9 but this Crowbar only knows layout 0: run a newer Crowbar";
    const NO_STEP_YET: &str = r#"{"success":true,"data":{"status":"migrating","detail":null}}"#;
    const STEP_FAILED: &str = r#"{"data":{"status":"halted","detail":{"reason":"step_failed","message":"boom","step":{"number":6,"name":"chat-ledger"},"backup":"/h/backups/1"}}}"#;

    fn timings(attempts: u32) -> Timings {
        Timings {
            health_poll: Duration::from_millis(1),
            health_attempts: attempts,
            health_probe_timeout: Duration::from_secs(2),
            ..Timings::default()
        }
    }

    fn daemon(bodies: Vec<&'static str>) -> FakeDaemon {
        FakeDaemon::answering(move |index, _| {
            let last = bodies.len().saturating_sub(1);
            (
                200,
                bodies
                    .get(index.min(last))
                    .copied()
                    .unwrap_or("{}")
                    .to_owned(),
            )
        })
    }

    type HealthCase = (&'static str, &'static [u8], Health);

    fn served_cases() -> Vec<HealthCase> {
        let step: Value = serde_json::from_str(MIGRATING).unwrap();
        let halt: Value = serde_json::from_str(HALTED).unwrap();
        let ready = |pid| Health::Ready { pid };
        vec![
            ("ok", OK.as_bytes(), ready(Some(4242))),
            (
                "migrating at a step",
                MIGRATING.as_bytes(),
                Health::Migrating {
                    progress: MigrationProgress::parse(&step["data"]["detail"]),
                },
            ),
            (
                "halted",
                HALTED.as_bytes(),
                Health::Halted(HaltDetail::parse(Some(&halt["data"]["detail"]))),
            ),
            (
                "migrating before the first step",
                NO_STEP_YET.as_bytes(),
                Health::Migrating { progress: None },
            ),
            (
                "halted without a detail",
                br#"{"success":true,"data":{"status":"halted"}}"#,
                Health::Halted(HaltDetail::parse(None)),
            ),
        ]
    }

    fn unnamed_cases() -> Vec<HealthCase> {
        let ready = |pid| Health::Ready { pid };
        vec![
            ("no state", br#"{"data":{"pid":7}}"#, ready(Some(7))),
            (
                "unknown state",
                br#"{"data":{"status":"resting","pid":7}}"#,
                ready(Some(7)),
            ),
            ("unreadable body", b"not json", ready(None)),
            ("no pid", br#"{"data":{"status":"ok"}}"#, ready(None)),
            ("pid zero", br#"{"data":{"pid":0}}"#, ready(None)),
        ]
    }

    #[test]
    fn every_health_body_maps_to_its_state() {
        for (name, body, expected) in served_cases().into_iter().chain(unnamed_cases()) {
            assert_eq!(parse_health(body), expected, "{name}");
        }
    }

    #[tokio::test(start_paused = true)]
    async fn a_daemon_on_an_older_api_ends_the_wait_as_update_required() {
        let daemon = FakeDaemon::answering(|_, _| (426, "{}".into()));
        let outcome = wait_with(&daemon, &timings(3), ignore).await;
        assert!(matches!(outcome, Err(Error::UpdateRequired)), "{outcome:?}");
    }

    #[test]
    fn a_halt_during_an_upgrade_names_its_step_and_backup() {
        let Health::Halted(detail) = parse_health(STEP_FAILED.as_bytes()) else {
            panic!("not halted")
        };
        assert_eq!(
            detail.step().map(|s| (s.number(), s.name())),
            Some((6, "chat-ledger"))
        );
        assert_eq!(
            (detail.reason(), detail.backup()),
            (Some("step_failed"), Some("/h/backups/1"))
        );
    }

    #[test]
    fn a_halt_before_any_step_names_neither_a_step_nor_a_backup() {
        let Health::Halted(detail) = parse_health(HALTED.as_bytes()) else {
            panic!("not halted")
        };
        assert_eq!(
            (detail.reason(), detail.message()),
            (Some("layout_newer"), HALT_MESSAGE)
        );
        assert_eq!((detail.step(), detail.backup()), (None, None));
    }

    fn ignore(_: Option<&MigrationProgress>) {}

    async fn heard_progress(daemon: &FakeDaemon) -> (Option<u32>, Vec<Option<MigrationProgress>>) {
        let mut heard = Vec::new();
        let pid = wait_with(daemon, &timings(1), |progress| {
            heard.push(progress.cloned());
        })
        .await
        .unwrap();
        (pid, heard)
    }

    #[tokio::test(start_paused = true)]
    async fn a_migrating_daemon_is_waited_for_without_spending_the_budget_and_progress_is_reported_once_per_change()
     {
        let daemon = daemon(vec![NO_STEP_YET, NO_STEP_YET, MIGRATING, MIGRATING, OK]);
        let (pid, heard) = heard_progress(&daemon).await;
        assert_eq!(pid, Some(4242));
        assert_eq!(heard.len(), 2, "no step, then the step: {heard:?}");
        assert_eq!(heard.first(), Some(&None), "starting");
        assert_eq!(
            heard
                .get(1)
                .and_then(Option::as_ref)
                .map(MigrationProgress::step),
            Some("workspace-paths-table")
        );
    }

    fn halted_on_a_newer_layout(outcome: &Result<Option<u32>, Error>) -> bool {
        matches!(outcome, Err(Error::Halted(detail))
            if detail.reason() == Some("layout_newer") && detail.message() == HALT_MESSAGE)
    }

    async fn assert_gave_up(cases: [(&str, FakeDaemon, u32); 2]) {
        for (name, daemon, attempts) in cases {
            let outcome = wait_with(&daemon, &timings(attempts), ignore).await;
            let gave_up = matches!(outcome, Err(Error::GaveUp(spent)) if spent == attempts);
            assert!(gave_up, "{name}: {outcome:?}");
            let dials = usize::try_from(attempts).unwrap();
            assert_eq!(daemon.dialled(), dials, "{name}: one dial per attempt");
        }
    }

    #[tokio::test(start_paused = true)]
    async fn a_daemon_that_halts_or_never_answers_well_ends_the_wait_with_the_reason() {
        let halted = wait_with(&daemon(vec![MIGRATING, HALTED]), &timings(30), ignore).await;
        assert!(halted_on_a_newer_layout(&halted), "{halted:?}");
        let unreachable = FakeDaemon::answering(|_, _| (200, String::new()))
            .refusing(|_| Some(std::io::Error::from(std::io::ErrorKind::NotFound)));
        let not_success = FakeDaemon::answering(|_, _| (503, "{}".into()));
        let cases = [
            ("never answers", unreachable, 2),
            ("not success", not_success, 3),
        ];
        assert_gave_up(cases).await;
    }
}
