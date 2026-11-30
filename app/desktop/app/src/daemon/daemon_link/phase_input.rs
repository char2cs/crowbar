use startup::{HaltReport, MigrationStep, Outage};
use supervisor::{DaemonEvent, HaltDetail};

fn halt_report(detail: &HaltDetail) -> HaltReport {
    let mut report = HaltReport::new(detail.message());
    if let Some(code) = detail.reason() {
        report = report.because(code);
    }
    if let Some(step) = detail.step() {
        report = report.at_step(step.number(), step.name());
    }
    if let Some(path) = detail.backup() {
        report = report.backed_up_to(path);
    }
    report
}

pub(crate) fn phase_input(event: &DaemonEvent) -> startup::Input {
    match event {
        DaemonEvent::Migrating { progress } => startup::Input::Migrating {
            step: progress
                .as_ref()
                .map(|p| MigrationStep::new(p.number(), p.step(), p.index(), p.total())),
        },
        DaemonEvent::Ready { .. } => startup::Input::Ready,
        DaemonEvent::Restarted => startup::Input::Restarted,
        DaemonEvent::Halted { detail } => startup::Input::Halted(halt_report(detail)),
        DaemonEvent::Unhealthy => startup::Input::Unavailable(Outage::Unresponsive),
        DaemonEvent::Recovering {
            attempt, reason, ..
        } => startup::Input::Unavailable(Outage::Recovering {
            attempt: *attempt,
            reason: reason.clone(),
        }),
        DaemonEvent::GaveUp { report } => startup::Input::Unavailable(Outage::GaveUp {
            report: report.clone(),
        }),
        DaemonEvent::Stopped => startup::Input::Unavailable(Outage::Stopped),
        _ => startup::Input::Starting,
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use startup::HaltReport;

    use super::*;

    #[test]
    fn every_event_maps_to_its_screen() {
        let said = serde_json::json!({"reason": "io_failed", "message": "disk"});
        let cases = [
            (DaemonEvent::Starting, startup::Input::Starting),
            (DaemonEvent::Restarted, startup::Input::Restarted),
            (DaemonEvent::Ready { pid: Some(7) }, startup::Input::Ready),
            (
                DaemonEvent::Migrating { progress: None },
                startup::Input::Migrating { step: None },
            ),
            (
                DaemonEvent::Halted {
                    detail: HaltDetail::parse(Some(&said)),
                },
                startup::Input::Halted(HaltReport::new("disk").because("io_failed")),
            ),
        ];
        check(cases);
    }

    #[test]
    fn a_halt_carries_its_step_and_backup_to_the_screen() {
        let said = serde_json::json!({
            "reason": "step_failed",
            "message": "no space",
            "step": {"number": 6, "name": "chat-ledger"},
            "backup": "/b.tar.gz",
        });
        let detail = HaltDetail::parse(Some(&said));
        let report = HaltReport::new("no space")
            .because("step_failed")
            .at_step(6, "chat-ledger")
            .backed_up_to("/b.tar.gz");
        check([(
            DaemonEvent::Halted { detail },
            startup::Input::Halted(report),
        )]);
    }

    #[test]
    fn outages_map_to_their_screens() {
        let cases = [
            (
                DaemonEvent::Unhealthy,
                startup::Input::Unavailable(Outage::Unresponsive),
            ),
            (
                DaemonEvent::Recovering {
                    attempt: 2,
                    delay: Duration::from_secs(1),
                    reason: "exit 1".into(),
                },
                startup::Input::Unavailable(Outage::Recovering {
                    attempt: 2,
                    reason: "exit 1".into(),
                }),
            ),
            (
                DaemonEvent::GaveUp { report: "r".into() },
                startup::Input::Unavailable(Outage::GaveUp { report: "r".into() }),
            ),
            (
                DaemonEvent::Stopped,
                startup::Input::Unavailable(Outage::Stopped),
            ),
        ];
        check(cases);
    }

    fn check<const N: usize>(cases: [(DaemonEvent, startup::Input); N]) {
        for (event, expected) in cases {
            assert_eq!(phase_input(&event), expected, "{event:?}");
        }
    }
}
