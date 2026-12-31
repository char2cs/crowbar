use std::time::Instant;

use crate::page::Page;
use crate::page::arrangement::Arrangement;
use crate::page::place::Place;
use crate::slide::motion::Motion;
use crate::slide::ways::Ways;
use crate::stage::Stage;
use crate::stage::moment::Moment;
use crate::stage::settling::Settling;

impl Stage {
    pub(crate) fn fit(
        &mut self,
        moment: Moment,
    ) {
        if moment.room == self.room {
            return;
        }
        let before = *self;
        self.room = moment.room;
        self.pages.measure_with(self.page_ways());
        self.path.measure_with(self.level_ways(moment.now));
        self.settling =
            (moment.motion == Motion::Full).then(|| self.settling_from(&before, moment.now));
    }

    pub(crate) fn fitted(
        &self,
        moment: Moment,
    ) -> Self {
        let mut fitted = *self;
        fitted.fit(moment);
        fitted
    }

    pub(crate) fn page_ways(&self) -> Ways {
        let arrangement = Arrangement::of(self.room);
        let travel = |from: Page| arrangement.travel(from.stop(), self.room);
        Ways {
            first: travel(Page::Threads),
            second: travel(Page::Thread),
            third: travel(Page::Code),
        }
    }

    pub(crate) fn level_ways(
        &self,
        now: Instant,
    ) -> Ways {
        Ways::alike(self.target_place(Page::Threads, now).width())
    }

    fn settling_from(
        &self,
        before: &Self,
        since: Instant,
    ) -> Settling {
        let pages = Page::ALL.map(|page| {
            let (apart, speed) = self.left_over(page, before, since);
            (page, apart, speed)
        });
        Settling { since, pages }
    }

    pub(crate) fn place(
        &self,
        page: Page,
        now: Instant,
    ) -> Place {
        self.target_place(page, now)
            .plus(self.still_to_settle(page, now).0)
    }

    pub(crate) fn still_to_settle(
        &self,
        page: Page,
        now: Instant,
    ) -> (Place, Place) {
        self.settling
            .map_or_default(|settling| settling.of(page, now))
    }

    fn left_over(
        &self,
        page: Page,
        before: &Self,
        now: Instant,
    ) -> (Place, Place) {
        let is_beneath = before.is_beneath_others(page, now);
        if is_beneath {
            return (Place::default(), Place::default());
        }
        let (was, target) = (before.place(page, now), self.target_place(page, now));
        let apart = was.minus(target);
        let speed = before
            .place_speed(page, now)
            .minus(self.target_speed(page, now));
        let left_sticks = was.left >= before.room.width && target.left >= self.room.width;
        let right_sticks = was.right >= before.room.width && target.right >= self.room.width;
        let moves = (
            f32::from(u8::from(!left_sticks)),
            f32::from(u8::from(!right_sticks)),
        );
        let kept = |place: Place| Place {
            left: place.left * moves.0,
            right: place.right * moves.1,
            ..place
        };
        (kept(apart), kept(speed))
    }

    fn target_place(
        &self,
        page: Page,
        now: Instant,
    ) -> Place {
        Arrangement::of(self.room).place(page, (self.pages.position(now), self.room))
    }

    fn target_speed(
        &self,
        page: Page,
        now: Instant,
    ) -> Place {
        Arrangement::of(self.room)
            .change(page, (self.pages.position(now), self.room))
            .times(self.pages.speed(now))
    }

    pub(crate) fn place_speed(
        &self,
        page: Page,
        now: Instant,
    ) -> Place {
        self.target_speed(page, now)
            .plus(self.still_to_settle(page, now).1)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::gesture::Gesture;
    use crate::gesture::layer::Layer;
    use crate::page::Page::{Code, Files, Thread, Threads};
    use crate::scene::Scene;
    use crate::scene::page_place::PagePlace;
    use crate::test_support::{
        LARGE, ON_ITS_SIDE, PHONE, SIDEWAYS, UPRIGHT, at_rest, each_with, largest_jump, later,
        place, reduced, start, turned,
    };

    const LARGE_UPRIGHT: f32 = 1032.0;
    const TURNS: [(f32, f32); 10] = [
        (UPRIGHT, ON_ITS_SIDE),
        (ON_ITS_SIDE, UPRIGHT),
        (LARGE_UPRIGHT, LARGE),
        (LARGE, LARGE_UPRIGHT),
        (PHONE, UPRIGHT),
        (UPRIGHT, PHONE),
        (679.0, 680.0),
        (680.0, 679.0),
        (320.0, LARGE),
        (LARGE, 320.0),
    ];

    fn sliding(
        (from, to): (Page, Page),
        width: f32,
    ) -> (Stage, Moment) {
        let began = start(width);
        let mut stage = Stage::resting(from, 0, width);
        stage.open(to, began);
        (stage, later(began, 90))
    }

    type Turn = ((Page, Page), (f32, f32));

    fn all_turns() -> impl Iterator<Item = Turn> {
        each_with(each_with(Page::ALL, Page::ALL), TURNS)
    }

    fn speeds(
        stage: &Stage,
        scene: &Scene,
        moment: Moment,
    ) -> Vec<f32> {
        let speeds = scene
            .visible()
            .map(|place| stage.place_speed(place.page, moment.now).left);
        speeds.collect()
    }

    fn jumps_at_once(
        (was, is): (PagePlace, PagePlace),
        (from, to): (f32, f32),
    ) -> bool {
        let (right_was, right_is) = (was.x + was.width, is.x + is.width);
        let keeps_to_the_window = right_was > from - 0.01 && right_is > to - 0.01;
        let left_jumps = (is.x - was.x).abs() > 0.05;
        let right_jumps = (right_is - right_was).abs() > 0.05;
        left_jumps || right_jumps && !keeps_to_the_window
    }

    #[test]
    fn turning_moves_no_edge_at_once_except_those_that_keep_to_the_window() {
        for (way, (from, to)) in all_turns() {
            let (mut stage, moment) = sliding(way, from);
            let before = stage.scene(moment);
            stage.fit(turned(moment, to));
            let after = stage.scene(turned(moment, to));
            let mut pairs = before.visible().map(|was| (*was, place(&after, was.page)));
            let jump = pairs.find(|pair| jumps_at_once(*pair, (from, to)));
            assert_eq!(jump, None, "{way:?} {from} to {to}");
        }
    }

    #[test]
    fn turning_changes_no_speed_at_once() {
        for (way, (from, to)) in all_turns() {
            let (mut stage, moment) = sliding(way, from);
            let (old, scene) = (stage, stage.scene(moment));
            stage.fit(turned(moment, to));
            let (was, is) = (speeds(&old, &scene, moment), speeds(&stage, &scene, moment));
            let changed = was.iter().zip(&is).any(|(was, is)| (was - is).abs() > 0.5);
            assert!(!changed, "{way:?} {from} to {to}: {was:?} {is:?}");
        }
    }

    #[test]
    fn a_turned_stage_comes_to_rest_where_a_fresh_one_stands() {
        for (way, (from, to)) in all_turns() {
            let (mut stage, moment) = sliding(way, from);
            stage.fit(turned(moment, to));
            let rest = turned(at_rest(moment), to);
            let mut fresh = Stage::resting(stage.opened(), 0, to);
            assert_eq!(
                stage.scene(rest),
                fresh.scene(rest),
                "{way:?} {from} to {to}"
            );
            assert!(!stage.is_moving(rest));
        }
    }

    #[test]
    fn a_turned_stage_moves_even_before_it_is_drawn_again() {
        for (from, to) in TURNS {
            let moment = turned(start(from), to);
            let stage = Stage::resting(Files, 0, from);
            assert!(stage.is_moving(moment), "{from} to {to}");
            assert!(!stage.is_moving(reduced(moment)), "{from} to {to}");
        }
    }

    #[test]
    fn a_drawn_turn_is_on_its_way_until_every_page_has_settled() {
        for (from, to) in TURNS {
            let moment = turned(start(from), to);
            let mut stage = Stage::resting(Files, 0, from);
            stage.fit(moment);
            assert!(stage.is_moving(later(moment, 90)), "{from} to {to}");
            assert!(!stage.is_moving(at_rest(moment)), "{from} to {to}");
        }
    }

    #[test]
    fn what_happens_right_after_turning_happens_at_the_new_width() {
        type Act = fn(&mut Stage, Moment);
        let cases: [Act; 7] = [
            |stage, now| stage.open(Code, now),
            |stage, now| stage.open_level(1, now),
            |stage, now| stage.open_strip(now),
            |stage, now| stage.shut_strip(now),
            |stage, now| stage.begin(Gesture::Strip, now),
            |stage, now| stage.follow(90.0, now),
            |stage, now| stage.release(300.0, now),
        ];
        for (act, (from, to)) in each_with(cases, TURNS) {
            let moment = turned(start(from), to);
            let mut stage = Stage::resting(Files, 0, from);
            stage.begin(Gesture::Back(Layer::Pages), start(from));
            stage.follow(40.0, start(from));
            let mut drawn = stage;
            drawn.fit(moment);
            act(&mut drawn, moment);
            act(&mut stage, moment);
            assert_eq!(stage, drawn, "{from} to {to}");
        }
    }

    #[test]
    fn a_page_that_was_covered_is_in_its_place_when_it_is_uncovered() {
        let moment = turned(start(PHONE), UPRIGHT);
        let mut stage = Stage::resting(Thread, 0, PHONE);
        assert_eq!(place(&stage.scene(moment), Threads).x, 0.0);
    }

    fn held_edge(
        scene: &Scene,
        gesture: Gesture,
    ) -> f32 {
        let top_level = scene.levels.last().map(|place| place.x);
        let is_a_folder = gesture == Gesture::Back(Layer::Path);
        let folder = top_level.filter(|_| is_a_folder);
        folder.unwrap_or_else(|| place(scene, Files).x)
    }

    #[test]
    fn a_finger_keeps_hold_while_the_window_changes() {
        let cases = [
            (Files, Gesture::Back(Layer::Pages), (UPRIGHT, ON_ITS_SIDE)),
            (Threads, Gesture::Back(Layer::Path), (PHONE, UPRIGHT)),
        ];
        for (opened, gesture, (from, to)) in cases {
            let began = reduced(start(from));
            let mut stage = Stage::resting(opened, 2, from);
            stage.begin(gesture, began);
            stage.follow(60.0, began);
            let other = turned(began, to);
            let before = held_edge(&stage.scene(other), gesture);
            stage.follow(100.0, other);
            let moved = held_edge(&stage.scene(other), gesture) - before;
            assert!((moved - 40.0).abs() < 0.05, "{gesture:?}: {moved}");
        }
    }

    #[test]
    fn a_page_that_stays_at_the_edge_follows_a_window_that_is_dragged() {
        let cases = [(PHONE, Thread), (900.0, Thread), (1300.0, Code)];
        for (width, opened) in cases {
            let mut stage = Stage::resting(opened, 0, width);
            let wider = start(width + 7.0);
            stage.fit(wider);
            let page = place(&stage.scene(wider), opened);
            let short_of = (page.x + page.width - width - 7.0).abs();
            assert!(short_of < 0.01, "{opened:?} at {width}: {short_of}");
        }
    }

    #[test]
    fn sides_that_change_move_what_is_read_without_a_jump() {
        const ROUND: f32 = 874.0;
        for (from, to) in [(ROUND.into(), SIDEWAYS), (SIDEWAYS, ROUND.into())] {
            let moment = turned(start(from), to);
            let mut stage = Stage::resting(Thread, 0, from);
            let (was, fresh) = (
                stage.scene(start(from)),
                Stage::resting(Thread, 0, to).scene(moment),
            );
            let left = |scene: &Scene| place(scene, Threads).sides.left;
            assert!(stage.is_moving(moment), "{from:?}");
            let is = stage.scene(moment);
            assert!((left(&was) - left(&is)).abs() < 0.05, "{from:?}");
            assert_eq!(stage.scene(at_rest(moment)), fresh, "{from:?}");
        }
    }

    #[test]
    fn with_reduced_motion_everything_is_in_its_new_place_at_once() {
        for (from, to) in TURNS {
            let moment = reduced(start(to));
            let mut stage = Stage::resting(Files, 0, from);
            stage.fit(moment);
            let fresh = Stage::resting(Files, 0, to).scene(moment);
            assert_eq!(stage.scene(moment), fresh, "{from} to {to}");
        }
    }

    #[test]
    fn a_wide_stage_keeps_the_page_it_had_when_it_becomes_narrow_again() {
        for page in Page::ALL {
            let moment = start(PHONE);
            let mut stage = Stage::resting(page, 0, PHONE);
            stage.fit(turned(moment, UPRIGHT));
            stage.fit(moment);
            assert_eq!(stage.opened(), page);
            let fresh = Stage::resting(page, 0, PHONE).scene(at_rest(moment));
            let jump = largest_jump(&fresh, &stage.scene(at_rest(moment)));
            assert_eq!(jump, 0.0, "{page:?}");
        }
    }
}
