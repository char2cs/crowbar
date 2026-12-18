use ui::{ToastContent, ToastKind, ToastLifetime};

use crate::daemon::backend::notice::notice_act::NoticeAct;
use crate::daemon::backend::status::backend_status::BackendStatus;
use crate::daemon::backend::status::reach::Reach;
use crate::daemon::backend::status::warned::Warned;

const UNAVAILABLE: &str = "Backend unavailable";
const RECONNECTING: &str = "Reconnecting…";
const RECONNECTED: &str = "Reconnected";
const RESTORED: &str = "Backend connection restored.";

#[derive(Debug, Default)]
pub(crate) struct ConnectionNotice {
    followed: Option<BackendStatus>,
    warned: Warned,
    reach: Reach,
}

impl ConnectionNotice {
    pub(crate) fn follow(
        &mut self,
        status: BackendStatus,
    ) -> NoticeAct {
        if self.followed.as_ref() == Some(&status) {
            return NoticeAct::Keep;
        }
        let act = match status {
            BackendStatus::CrashLoop(_) | BackendStatus::Migrating => self.withdraw(),
            BackendStatus::Connected => self.recover(),
            BackendStatus::Disconnected => NoticeAct::WarnLater,
        };
        self.followed = Some(status);
        act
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

    fn recover(&mut self) -> NoticeAct {
        let reconnecting = self.reach == Reach::Reached;
        self.reach = Reach::Reached;
        if self.warned == Warned::No {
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
        let act = notice.follow(status.clone());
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
        use BackendStatus::{Connected, Disconnected, Migrating};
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
            (
                &[Connected, Disconnected, Migrating, Connected],
                vec![
                    NoticeAct::Settle,
                    NoticeAct::WarnLater,
                    NoticeAct::Dismiss,
                    NoticeAct::Settle,
                ],
            ),
        ];
        assert_cases(cases);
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
