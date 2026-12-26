use store::LocalLink;
use supervisor::DaemonEvent;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum BackendStatus {
    Connected,
    Disconnected,
    Migrating,
    CrashLoop(String),
}

pub(crate) fn backend_status(
    event: Option<&DaemonEvent>,
    link: LocalLink,
) -> BackendStatus {
    if link == LocalLink::Live {
        return BackendStatus::Connected;
    }
    match event {
        Some(DaemonEvent::GaveUp { report }) => BackendStatus::CrashLoop(report.clone()),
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
        let (lost, live) = (LocalLink::Lost, LocalLink::Live);
        let gave_up = DaemonEvent::GaveUp { report: "r".into() };
        let migrating = DaemonEvent::Migrating { progress: None };
        let ready = DaemonEvent::Ready { pid: None };
        let cases = [
            (Some(&gave_up), live, BackendStatus::Connected),
            (Some(&gave_up), lost, BackendStatus::CrashLoop("r".into())),
            (Some(&migrating), lost, BackendStatus::Migrating),
            (Some(&migrating), live, BackendStatus::Connected),
            (Some(&ready), lost, BackendStatus::Disconnected),
            (None, lost, BackendStatus::Disconnected),
            (None, LocalLink::Unfollowed, BackendStatus::Connected),
        ];
        for (event, link, status) in cases {
            assert_eq!(backend_status(event, link), status, "{event:?} {link:?}");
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
