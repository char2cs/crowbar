use std::time::Duration;

use store::LinkRecovery;
use ui::{ToastContent, ToastKind, ToastLifetime};

use crate::daemon::backend::notice::notice_act::NoticeAct;
use crate::daemon::backend::status::backend_status::BackendStatus;
use crate::daemon::backend::status::reach::Reach;
use crate::daemon::backend::status::warned::Warned;

const UNAVAILABLE: &str = "Backend unavailable";
const RECONNECTING: &str = "Reconnecting…";
const RECONNECTED: &str = "Reconnected";
const RESTORED: &str = "Backend connection restored.";

pub(crate) const SHOW_DELAY: Duration = Duration::from_millis(500);

#[derive(Debug, Default)]
pub(crate) struct ConnectionNotice {
    followed: Option<(BackendStatus, Option<LinkRecovery>)>,
    warned: Warned,
    reach: Reach,
}

impl ConnectionNotice {
    pub(crate) fn follow(
        &mut self,
        (status, recovery): (BackendStatus, Option<LinkRecovery>),
    ) -> NoticeAct {
        let followed = (self.read(status), recovery);
        if self.followed.as_ref() == Some(&followed) {
            return NoticeAct::Keep;
        }
        let act = match followed.0 {
            BackendStatus::CrashLoop(_) | BackendStatus::Migrating => self.withdraw(),
            BackendStatus::Connected => self.recover(recovery),
            BackendStatus::Disconnected => NoticeAct::WarnLater,
        };
        self.followed = Some(followed);
        act
    }

    fn read(
        &self,
        status: BackendStatus,
    ) -> BackendStatus {
        match status {
            BackendStatus::Migrating if self.reach == Reach::Reached => BackendStatus::Disconnected,
            other => other,
        }
    }

    pub(crate) fn sees_a_connection(&self) -> bool {
        matches!(self.followed, Some((BackendStatus::Connected, _)))
    }

    pub(crate) fn warn(&mut self) -> (ToastContent, ToastLifetime) {
        self.warned = Warned::Yes;
        let warning = ToastContent::new(ToastKind::Warning, RECONNECTING).titled(UNAVAILABLE);
        (warning, ToastLifetime::Pinned)
    }

    fn withdraw(&mut self) -> NoticeAct {
        self.warned = Warned::No;
        NoticeAct::Dismiss
    }

    fn recover(
        &mut self,
        recovery: Option<LinkRecovery>,
    ) -> NoticeAct {
        let reconnecting = self.reach == Reach::Reached;
        self.reach = Reach::Reached;
        let crashed = matches!(self.followed, Some((BackendStatus::CrashLoop(_), _)));
        let unseen = self.followed.as_ref().map(|followed| followed.1) != Some(recovery);
        let outlasted = recovery.is_some_and(|ended| ended.lasted >= SHOW_DELAY);
        let missed = !crashed && unseen && outlasted;
        if self.warned == Warned::No && !missed {
            return NoticeAct::Settle;
        }
        self.warned = Warned::No;
        if !reconnecting {
            return NoticeAct::Dismiss;
        }
        let back = ToastContent::new(ToastKind::Success, RESTORED).titled(RECONNECTED);
        NoticeAct::Renew(back, ToastLifetime::Auto)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn acts(statuses: &[BackendStatus]) -> Vec<NoticeAct> {
        let mut notice = ConnectionNotice::default();
        statuses
            .iter()
            .map(|status| step(&mut notice, status))
            .collect()
    }

    fn step(
        notice: &mut ConnectionNotice,
        status: &BackendStatus,
    ) -> NoticeAct {
        let act = notice.follow((status.clone(), None));
        if act == NoticeAct::WarnLater {
            notice.warn();
        }
        act
    }

    fn reconnected() -> NoticeAct {
        let back = ToastContent::new(ToastKind::Success, RESTORED).titled(RECONNECTED);
        NoticeAct::Renew(back, ToastLifetime::Auto)
    }

    type Case<'a> = (&'a [BackendStatus], Vec<NoticeAct>);

    fn assert_cases(cases: Vec<Case<'_>>) {
        for (statuses, expected) in cases {
            assert_eq!(acts(statuses), expected, "{statuses:?}");
        }
    }

    #[test]
    fn an_outage_warns_after_a_moment_and_its_end_says_reconnected_once() {
        use BackendStatus::{Connected, Disconnected};
        let cases: Vec<Case<'_>> = vec![
            (&[Connected], vec![NoticeAct::Settle]),
            (
                &[Connected, Disconnected, Disconnected, Connected],
                vec![
                    NoticeAct::Settle,
                    NoticeAct::WarnLater,
                    NoticeAct::Keep,
                    reconnected(),
                ],
            ),
        ];
        assert_cases(cases);
    }

    #[test]
    fn a_reached_backend_that_is_away_reads_the_same_in_every_order_of_events() {
        use BackendStatus::{Connected, Disconnected, Migrating};
        let outages: [&[BackendStatus]; 4] = [
            &[Disconnected],
            &[Disconnected, Migrating],
            &[Migrating],
            &[Migrating, Disconnected],
        ];
        for outage in outages {
            let statuses = [&[Connected], outage, &[Connected]].concat();
            let mut acted = acts(&statuses);
            acted.retain(|act| *act != NoticeAct::Keep);
            assert_eq!(
                acted,
                vec![NoticeAct::Settle, NoticeAct::WarnLater, reconnected()],
                "{statuses:?}"
            );
        }
    }

    fn lasting(millis: u64) -> LinkRecovery {
        LinkRecovery {
            at: std::time::Instant::now(),
            lasted: Duration::from_millis(millis),
        }
    }

    fn connected_then(between: Option<BackendStatus>) -> ConnectionNotice {
        let mut notice = ConnectionNotice::default();
        let statuses = std::iter::once(BackendStatus::Connected).chain(between);
        let followed: Vec<NoticeAct> = statuses
            .map(|status| notice.follow((status, None)))
            .collect();
        assert_eq!(followed.first(), Some(&NoticeAct::Settle));
        notice
    }

    #[test]
    fn an_outage_that_outlasted_the_delay_is_told_however_late_the_shell_reads_it() {
        use BackendStatus::{Connected, CrashLoop, Disconnected};
        let (short, long) = (Some(lasting(100)), Some(lasting(900)));
        let crashed = CrashLoop("r".into());
        let cases = [
            (
                "read before the warning ran",
                Some(Disconnected),
                long,
                reconnected(),
            ),
            ("never read as lost", None, long, reconnected()),
            ("a blip", Some(Disconnected), short, NoticeAct::Settle),
            (
                "a crash loop said its own",
                Some(crashed),
                long,
                NoticeAct::Settle,
            ),
        ];
        for (name, between, recovery, wanted) in cases {
            let mut notice = connected_then(between);
            assert_eq!(notice.follow((Connected, recovery)), wanted, "{name}");
        }
        let mut launch = ConnectionNotice::default();
        assert_eq!(launch.follow((Connected, long)), NoticeAct::Dismiss);
    }

    #[test]
    fn a_connection_is_seen_only_while_the_last_status_followed_is_connected() {
        use BackendStatus::{Connected, Disconnected};
        let mut notice = ConnectionNotice::default();
        let mut seen = vec![notice.sees_a_connection()];
        for status in [Disconnected, Connected, Disconnected] {
            step(&mut notice, &status);
            seen.push(notice.sees_a_connection());
        }
        assert_eq!(seen, [false, false, true, false]);
    }

    #[test]
    fn the_launch_never_says_reconnected() {
        use BackendStatus::{Connected, CrashLoop, Disconnected, Migrating};
        let crash_loop = [Disconnected, CrashLoop("r".into()), Connected];
        let cases: Vec<Case<'_>> = vec![
            (
                &crash_loop,
                vec![NoticeAct::WarnLater, NoticeAct::Dismiss, NoticeAct::Settle],
            ),
            (
                &[Migrating, Connected],
                vec![NoticeAct::Dismiss, NoticeAct::Settle],
            ),
            (
                &[Disconnected, Connected],
                vec![NoticeAct::WarnLater, NoticeAct::Dismiss],
            ),
        ];
        assert_cases(cases);
    }
}
