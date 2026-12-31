use std::time::{Duration, Instant};

use crate::session::Command;
use crate::session::RowId;
use crate::view::tree::removal::deletion::removal_kind::RemovalKind;
use crate::view::tree::removal::deletion::tray::deadline::Deadline;

const MILLIS_PER_SECOND: u128 = 1000;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Hold {
    pub row: RowId,
    pub kind: RemovalKind,
    pub label: String,
    pub deadline: Deadline,
    pub run: Option<Command>,
}

impl Hold {
    pub fn seconds_left(
        &self,
        now: Instant,
    ) -> u64 {
        let Deadline::At(deadline) = self.deadline else {
            return 0;
        };
        let left = deadline.saturating_duration_since(now);
        left.as_millis()
            .div_ceil(MILLIS_PER_SECOND)
            .try_into()
            .unwrap_or(u64::MAX)
    }

    pub fn refusal_title(&self) -> String {
        format!("Couldn't remove {}", self.label)
    }

    pub(crate) fn command(&self) -> Command {
        let plain = || Command::CommitRemoval(self.row.clone());
        self.run.clone().unwrap_or_else(plain)
    }

    pub(crate) fn is_due(
        &self,
        now: Instant,
    ) -> bool {
        matches!(self.deadline, Deadline::At(at) if at <= now)
    }

    pub fn drain(
        &self,
        now: Instant,
        total: Duration,
    ) -> f32 {
        let Deadline::At(deadline) = self.deadline else {
            return 0.0;
        };
        let left = deadline.saturating_duration_since(now).as_secs_f32();
        (left / total.as_secs_f32()).clamp(0.0, 1.0)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn hold_at(deadline: Deadline) -> Hold {
        Hold {
            row: RowId::from("c"),
            kind: RemovalKind::Chat,
            label: "chat".into(),
            deadline,
            run: None,
        }
    }

    type SecondCase = (&'static str, Option<u64>, u64, u64);

    const SECOND_CASES: &[SecondCase] = &[
        ("7.001s shows 8", Some(7_001), 0, 8),
        ("due shows 0", Some(7_001), 7_001, 0),
        ("confirm shows 0", None, 0, 0),
    ];

    fn deadline_after(
        now: Instant,
        millis: Option<u64>,
    ) -> Deadline {
        millis.map_or(Deadline::AwaitsConfirmation, |ms| {
            Deadline::At(now + Duration::from_millis(ms))
        })
    }

    #[test]
    fn seconds_round_up_and_clockless_holds_show_zero() {
        let now = Instant::now();
        for (name, deadline_ms, at_ms, expected) in SECOND_CASES {
            let deadline = deadline_after(now, *deadline_ms);
            let at = now + Duration::from_millis(*at_ms);
            assert_eq!(hold_at(deadline).seconds_left(at), *expected, "{name}");
        }
    }

    #[test]
    fn a_refusal_is_titled_by_the_row() {
        let hold = hold_at(Deadline::Committed);
        assert_eq!(hold.refusal_title(), "Couldn't remove chat");
    }

    #[test]
    fn the_drain_fraction_tracks_the_real_deadline() {
        let now = Instant::now();
        let hold = hold_at(Deadline::At(now + Duration::from_secs(2)));
        let total = Duration::from_secs(8);
        assert!(
            (hold.drain(now, total) - 0.25).abs() < 0.001,
            "2s of 8s left"
        );
        assert!(
            hold.drain(now + Duration::from_secs(5), total).abs() < f32::EPSILON,
            "empty after the deadline"
        );
    }
}
