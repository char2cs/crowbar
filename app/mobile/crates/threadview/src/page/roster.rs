use std::time::Instant;

use sidebar::{Activity, Attention, Deadline, RemovalTray, Row, RowKind};
use ui::Motion;

use crate::page::slip::Slip;

#[derive(Debug, Clone, Default)]
pub(crate) struct Roster {
    slips: Vec<Slip>,
}

impl Roster {
    pub(crate) fn resting(rows: &[Row]) -> Self {
        let slips = busy(rows).cloned().map(Slip::resting).collect();
        Self { slips }
    }

    pub(crate) fn follow(
        &mut self,
        (rows, tray): (&[Row], &RemovalTray),
        now: Instant,
        motion: Motion,
    ) {
        self.sweep(now, motion);
        let stays = |row: &&Row| {
            let hold = tray.get(&row.id);
            hold.is_none_or(|hold| hold.deadline != Deadline::Committed)
        };
        let held = std::mem::take(&mut self.slips);
        let slip_of = |row: &Row| held.iter().find(|slip| slip.row.id == row.id).cloned();
        let staying: Vec<Slip> = busy(rows)
            .filter(stays)
            .map(|row| match slip_of(row) {
                Some(mut slip) => {
                    slip.stay(row.clone(), now, motion);
                    slip
                },
                None => Slip::arriving(row.clone(), now, motion),
            })
            .collect();
        let is_gone = |slip: &Slip| staying.iter().all(|one| one.row.id != slip.row.id);
        let leaving: Vec<(usize, Slip)> = held
            .iter()
            .cloned()
            .enumerate()
            .filter(|(_, slip)| is_gone(slip))
            .collect();
        self.slips = staying;
        for (at, mut slip) in leaving {
            slip.leave(now, motion);
            self.slips.insert(at.min(self.slips.len()), slip);
        }
    }

    pub(crate) fn sweep(
        &mut self,
        now: Instant,
        motion: Motion,
    ) {
        self.slips
            .retain(|slip| slip.stays() || slip.is_moving(now, motion));
    }

    pub(crate) fn slips(&self) -> &[Slip] {
        &self.slips
    }

    pub(crate) fn heading_share(
        &self,
        now: Instant,
        motion: Motion,
    ) -> f32 {
        let shares = self.slips.iter().map(|slip| slip.share(now, motion));
        shares.fold(0.0, f32::max)
    }

    pub(crate) fn is_moving(
        &self,
        now: Instant,
        motion: Motion,
    ) -> bool {
        self.slips.iter().any(|slip| slip.is_moving(now, motion))
    }
}

fn busy(rows: &[Row]) -> impl Iterator<Item = &Row> {
    rows.iter().filter(|row| {
        let works = row.activity == Activity::Working;
        let waits = row.attention == Attention::Needed;
        row.kind == RowKind::Chat && (works || waits)
    })
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;
    use crate::test_support::rows::{home, working};

    const HALFWAY: Duration = Duration::from_millis(100);
    const DONE: Duration = Duration::from_millis(301);

    fn names(roster: &Roster) -> Vec<&str> {
        let slips = roster.slips().iter();
        slips.map(|slip| slip.row.id.as_str()).collect()
    }

    #[test]
    fn a_thread_that_ends_shrinks_in_its_place_and_is_gone() {
        let start = Instant::now();
        let motion = Motion::default();
        let mut roster = Roster::resting(&working(home(), &["drafts", "dark", "map"]));
        assert!(!roster.is_moving(start, motion));
        roster.follow(
            (
                &working(home(), &["drafts", "map"]),
                &RemovalTray::default(),
            ),
            start,
            motion,
        );
        assert_eq!(names(&roster), ["drafts", "dark", "map"]);
        let shares: Vec<f32> = roster
            .slips()
            .iter()
            .map(|slip| slip.share(start + HALFWAY, motion))
            .collect();
        assert!(shares.iter().any(|share| *share > 0.0 && *share < 1.0));
        roster.sweep(start + DONE, motion);
        assert_eq!(names(&roster), ["drafts", "map"]);
    }

    #[test]
    fn the_last_thread_takes_the_heading_with_it() {
        let start = Instant::now();
        let motion = Motion::default();
        let mut roster = Roster::resting(&working(home(), &["drafts"]));
        roster.follow((&home(), &RemovalTray::default()), start, motion);
        let shrunk = roster.heading_share(start + HALFWAY, motion);
        assert!(shrunk > 0.0 && shrunk < 1.0, "{shrunk}");
        roster.sweep(start + DONE, motion);
        assert!(roster.slips().is_empty());
        assert!(roster.heading_share(start + DONE, motion) <= 0.0);
    }

    #[test]
    fn a_thread_that_starts_grows_unless_motion_is_reduced() {
        let start = Instant::now();
        let cases = [(Motion::default(), true), (Motion::reduced(), false)];
        for (motion, grows) in cases {
            let mut roster = Roster::default();
            roster.follow(
                (&working(home(), &["map"]), &RemovalTray::default()),
                start,
                motion,
            );
            assert_eq!(roster.is_moving(start + HALFWAY, motion), grows);
        }
    }
}
