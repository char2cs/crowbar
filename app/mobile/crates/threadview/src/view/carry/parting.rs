use std::time::{Duration, Instant};

use sidebar::{ProjectId, RowId};
use ui::{CubicBezier, Glide, Motion};

use crate::view::carry::room::Room;

pub(crate) const SPAN: Duration = Duration::from_millis(300);
const CURVE: CubicBezier = CubicBezier::new(0.2, 0.8, 0.2, 1.0);

pub(crate) type Standing = (Option<RowId>, Option<RowId>);

#[derive(Debug, Clone)]
pub(crate) struct Parting {
    pub(crate) space: ProjectId,
    pub(crate) row: RowId,
    pub(crate) height: f32,
    pub(crate) head: f32,
    pub(crate) unsaid: Option<(Option<String>, String)>,
    pub(crate) from: Standing,
    pub(crate) to: Option<Room>,
    pub(crate) returns: bool,
    pub(crate) problem: Option<(String, String)>,
    openings: Vec<(Room, Glide)>,
}

impl Parting {
    pub(crate) fn new(
        space: ProjectId,
        row: RowId,
        (height, head): (f32, f32),
    ) -> Self {
        Self {
            space,
            row,
            height,
            head,
            unsaid: None,
            from: Standing::default(),
            to: None,
            returns: false,
            problem: None,
            openings: vec![(Room::Home, glide(1.0))],
        }
    }

    pub(crate) fn open(
        &mut self,
        room: Option<&Room>,
        now: Instant,
        motion: Motion,
    ) {
        let is_over = |one: &(Room, Glide)| one.1.target() <= 0.0 && !one.1.is_running(now, motion);
        self.openings.retain(|one| !is_over(one));
        let is_new = |room: &&Room| self.openings.iter().all(|one| &one.0 != *room);
        if let Some(room) = room.filter(is_new) {
            self.openings.push((room.clone(), glide(0.0)));
        }
        for (held, share) in &mut self.openings {
            let wanted = f32::from(u8::from(room == Some(held)));
            share.go_to(wanted, now, motion);
        }
    }

    pub(crate) fn turn_around(
        &mut self,
        now: Instant,
        motion: Motion,
    ) {
        let left = self.to.take().map(|room| (room, glide(1.0)));
        self.openings = left.into_iter().collect();
        self.open(Some(&Room::Home), now, motion);
    }

    pub(crate) fn shares(
        &self,
        now: Instant,
        motion: Motion,
    ) -> impl Iterator<Item = (&Room, f32)> {
        let share = move |one: &'_ (Room, Glide)| one.1.value(now, motion);
        self.openings.iter().map(move |one| (&one.0, share(one)))
    }

    pub(crate) fn is_moving(
        &self,
        now: Instant,
        motion: Motion,
    ) -> bool {
        let is_running = |one: &(Room, Glide)| one.1.is_running(now, motion);
        self.openings.iter().any(is_running)
    }
}

fn glide(share: f32) -> Glide {
    Glide::resting(share, SPAN, CURVE)
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use super::*;

    const LATER: Duration = Duration::from_secs(1);
    const FRAME: Duration = Duration::from_millis(16);

    fn shares(
        parting: &Parting,
        now: Instant,
        motion: Motion,
    ) -> Vec<(Room, f32)> {
        let kept = |(room, share): (&Room, f32)| (room.clone(), share);
        parting.shares(now, motion).map(kept).collect()
    }

    #[test]
    fn one_gap_closes_while_the_next_one_opens() {
        let (start, motion) = (Instant::now(), Motion::default());
        let mut parting = Parting::new("home".into(), "a".into(), (54.0, 54.0));
        assert_eq!(shares(&parting, start, motion), [(Room::Home, 1.0)]);
        let next = Room::Before("b".into());
        parting.open(Some(&next), start, motion);
        assert!(parting.is_moving(start, motion));
        let opened = [(Room::Home, 0.0), (next.clone(), 1.0)];
        assert_eq!(shares(&parting, start + LATER, motion), opened);
        parting.open(None, start + LATER, motion);
        assert_eq!(shares(&parting, start + LATER * 2, motion), [(next, 0.0)]);
    }

    #[test]
    fn turned_around_the_gap_it_went_to_closes_and_its_old_place_opens() {
        let cases = [Some(Room::Before("b".into())), None];
        for to in cases {
            let (start, motion) = (Instant::now(), Motion::default());
            let mut parting = Parting::new("home".into(), "a".into(), (54.0, 54.0));
            parting.to.clone_from(&to);
            parting.turn_around(start, motion);
            assert!(parting.is_moving(start, motion), "{to:?}");
            let left = to.iter().map(|room| (room.clone(), 0.0));
            let wanted: Vec<_> = left.chain([(Room::Home, 1.0)]).collect();
            assert_eq!(shares(&parting, start + LATER, motion), wanted);
        }
    }

    #[test]
    fn with_reduced_motion_a_gap_is_there_at_once() {
        let (start, motion) = (Instant::now(), Motion::reduced());
        let mut parting = Parting::new("home".into(), "a".into(), (54.0, 54.0));
        let next = Room::After("b".into());
        parting.open(Some(&next), start, motion);
        assert!(!parting.is_moving(start + FRAME, motion));
        assert_eq!(
            shares(&parting, start + FRAME, motion),
            [(Room::Home, 0.0), (next, 1.0)]
        );
    }
}
