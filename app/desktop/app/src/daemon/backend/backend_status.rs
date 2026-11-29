use store::LocalLink;
use supervisor::DaemonEvent;

use crate::daemon::backend::gate::Gate;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum BackendStatus {
    Connected,
    Disconnected,
    Migrating,
    CrashLoop(String),
}

pub(crate) fn backend_status(
    event: Option<&DaemonEvent>,
    (link, gate): (LocalLink, Gate),
) -> BackendStatus {
    let seen_serving = (link, gate) == (LocalLink::Live, Gate::Lifted);
    match event {
        Some(DaemonEvent::GaveUp { report }) if !seen_serving => {
            BackendStatus::CrashLoop(report.clone())
        },
        _ if link == LocalLink::Live => BackendStatus::Connected,
        Some(DaemonEvent::Migrating { .. }) => BackendStatus::Migrating,
        _ if link == LocalLink::Lost => BackendStatus::Disconnected,
        _ => BackendStatus::Connected,
    }
}

pub(crate) fn reports_answer(
    event: Option<&DaemonEvent>,
    link: LocalLink,
) -> bool {
    let waiting = matches!(
        event,
        Some(DaemonEvent::Starting | DaemonEvent::Restarted | DaemonEvent::Migrating { .. })
    );
    waiting && link == LocalLink::Live
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_status_is_the_streams_unless_the_supervisor_knows_more() {
        let lost = (LocalLink::Lost, Gate::Lifted);
        let live = (LocalLink::Live, Gate::Lifted);
        let gave_up = DaemonEvent::GaveUp { report: "r".into() };
        let migrating = DaemonEvent::Migrating { progress: None };
        let ready = DaemonEvent::Ready { pid: None };
        let covered = (LocalLink::Live, Gate::Covering);
        let unfollowed = (LocalLink::Unfollowed, Gate::Lifted);
        let cases = [
            (Some(&gave_up), live, BackendStatus::Connected),
            (
                Some(&gave_up),
                covered,
                BackendStatus::CrashLoop("r".into()),
            ),
            (Some(&gave_up), lost, BackendStatus::CrashLoop("r".into())),
            (Some(&ready), covered, BackendStatus::Connected),
            (Some(&migrating), lost, BackendStatus::Migrating),
            (Some(&migrating), live, BackendStatus::Connected),
            (Some(&ready), lost, BackendStatus::Disconnected),
            (None, lost, BackendStatus::Disconnected),
            (None, unfollowed, BackendStatus::Connected),
        ];
        for (event, seen, status) in cases {
            assert_eq!(backend_status(event, seen), status, "{event:?} {seen:?}");
        }
    }

    #[test]
    fn a_live_stream_is_reported_only_while_the_launch_is_not_ready() {
        let starting = DaemonEvent::Starting;
        let restarted = DaemonEvent::Restarted;
        let ready = DaemonEvent::Ready { pid: None };
        let gave_up = DaemonEvent::GaveUp { report: "r".into() };
        let cases = [
            (Some(&starting), LocalLink::Live, true),
            (Some(&restarted), LocalLink::Live, true),
            (Some(&ready), LocalLink::Live, false),
            (Some(&starting), LocalLink::Lost, false),
            (Some(&gave_up), LocalLink::Live, false),
            (None, LocalLink::Live, false),
        ];
        for (event, link, reported) in cases {
            assert_eq!(reports_answer(event, link), reported, "{event:?} {link:?}");
        }
    }
}
