use std::time::Instant;

use crate::page::Page;
use crate::page::arrangement::Arrangement;
use crate::page::place::Place;
use crate::slide::motion::Motion;
use crate::stage::Stage;
use crate::stage::moment::Moment;
use crate::stage::settling::Settling;

impl Stage {
    pub fn fit(
        &mut self,
        moment: Moment,
    ) {
        let has_same_width = moment.width.total_cmp(&self.width).is_eq();
        if has_same_width {
            return;
        }
        let before = *self;
        self.width = moment.width;
        self.settling =
            (moment.motion == Motion::Full).then(|| self.settling_from(&before, moment.now));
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
        let left_sticks = was.left >= before.width && target.left >= self.width;
        let right_sticks = was.right >= before.width && target.right >= self.width;
        let moves = Place {
            left: f32::from(u8::from(!left_sticks)),
            right: f32::from(u8::from(!right_sticks)),
            shade: 1.0,
        };
        let kept = |place: Place| Place {
            left: place.left * moves.left,
            right: place.right * moves.right,
            shade: place.shade,
        };
        (kept(apart), kept(speed))
    }

    fn target_place(
        &self,
        page: Page,
        now: Instant,
    ) -> Place {
        Arrangement::of(self.width).place(page, (self.pages.position(now), self.width))
    }

    fn target_speed(
        &self,
        page: Page,
        now: Instant,
    ) -> Place {
        Arrangement::of(self.width)
            .change(page, (self.pages.position(now), self.width))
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
    use crate::page::Page::{Code, Files, Thread};
    use crate::scene::Scene;
    use crate::scene::page_place::PagePlace;
    use crate::test_support::{
        LARGE, ON_ITS_SIDE, PHONE, UPRIGHT, at_rest, each_with, largest_jump, later, place,
        reduced, start, turned,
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
            let fresh = Stage::resting(stage.opened(), 0, to);
            assert_eq!(
                stage.scene(rest),
                fresh.scene(rest),
                "{way:?} {from} to {to}"
            );
            assert!(!stage.is_moving(rest));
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
