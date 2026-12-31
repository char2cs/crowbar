pub(crate) mod back;
pub(crate) mod choice;
pub(crate) mod drag;
pub(crate) mod fit;
pub(crate) mod moment;
pub(crate) mod settling;
pub(crate) mod sight;

use crate::page::Page;
use crate::page::arrangement::Arrangement;
use crate::page::room::Room;
use crate::slide::Slide;
use crate::slide::spring::Spring;
use crate::stage::moment::Moment;
use crate::stage::settling::Settling;

pub const STRIP_WIDTH: f32 = 88.0;
const SHUT: f32 = 0.0;
const OPEN: f32 = 1.0;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct Stage {
    pages: Slide,
    path: Slide,
    strip: Slide,
    deepest: u16,
    room: Room,
    settling: Option<Settling>,
}

impl Stage {
    #[must_use]
    pub fn resting(
        page: Page,
        level: u16,
        room: impl Into<Room>,
    ) -> Self {
        Self {
            pages: Slide::resting(page.stop(), Spring::Page),
            path: Slide::resting(f32::from(level), Spring::Page),
            strip: Slide::resting(SHUT, Spring::Strip),
            deepest: level,
            room: room.into(),
            settling: None,
        }
    }

    #[must_use]
    pub fn opened(&self) -> Page {
        Page::at(self.pages.target())
    }

    #[must_use]
    pub fn level(&self) -> u16 {
        (0..=self.deepest)
            .find(|level| f32::from(*level) >= self.path.target())
            .unwrap_or(self.deepest)
    }

    #[must_use]
    pub fn shows_strip(&self) -> bool {
        self.strip.target() > SHUT
    }

    #[must_use]
    pub fn is_moving(
        &self,
        moment: Moment,
    ) -> bool {
        let fitted = self.fitted(moment);
        let is_settling = fitted
            .settling
            .is_some_and(|settling| !settling.is_over(moment.now));
        let slides = [fitted.pages, fitted.path, fitted.strip];
        is_settling || slides.iter().any(|slide| slide.is_moving(moment.now))
    }

    pub fn open(
        &mut self,
        page: Page,
        moment: Moment,
    ) {
        self.let_go(moment);
        self.skip_pages_that_look_alike(moment);
        let first = Arrangement::of(self.room).first_stop();
        self.pages
            .go(page.stop().max(first), moment.now, moment.motion);
    }

    pub fn open_level(
        &mut self,
        level: u16,
        moment: Moment,
    ) {
        self.let_go(moment);
        if !self.path.is_moving(moment.now) {
            self.deepest = self.level();
        }
        self.deepest = self.deepest.max(level);
        self.path.go(f32::from(level), moment.now, moment.motion);
    }

    pub fn open_strip(
        &mut self,
        moment: Moment,
    ) {
        self.move_strip(OPEN, moment);
    }

    pub fn shut_strip(
        &mut self,
        moment: Moment,
    ) {
        self.move_strip(SHUT, moment);
    }

    fn move_strip(
        &mut self,
        target: f32,
        moment: Moment,
    ) {
        self.let_go(moment);
        self.strip.go(target, moment.now, moment.motion);
    }

    fn let_go(
        &mut self,
        moment: Moment,
    ) {
        self.release(0.0, moment);
    }

    fn skip_pages_that_look_alike(
        &mut self,
        moment: Moment,
    ) {
        let first = Arrangement::of(self.room).first_stop();
        if self.pages.position(moment.now) < first {
            self.pages = Slide::resting(first, Spring::Page);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::page::Page::{Code, Files, Thread, Threads};
    use crate::test_support::{
        ON_ITS_SIDE, PHONE, UPRIGHT, at_rest, each_with, largest_jump, later, place, reduced, start,
    };

    fn speeds(
        stage: &Stage,
        moment: Moment,
    ) -> [f32; 2] {
        [Thread, Code].map(|page| stage.place_speed(page, moment.now).left)
    }

    #[test]
    fn opening_another_page_in_between_changes_neither_place_nor_speed() {
        let ways = each_with(each_with(Page::ALL, Page::ALL), Page::ALL);
        for (((from, to), other), width) in each_with(ways, [PHONE, UPRIGHT, ON_ITS_SIDE]) {
            let began = start(width);
            let mut stage = Stage::resting(from, 0, width);
            stage.open(to, began);
            let moment = later(began, 90);
            let mut before = stage;
            stage.open(other, moment);
            let jump = largest_jump(&before.scene(moment), &stage.scene(moment));
            assert!(jump < 0.05, "{from:?} {to:?} {other:?} {width}: {jump}");
            let (was, is) = (speeds(&before, moment), speeds(&stage, moment));
            let changed = was.iter().zip(is).any(|(was, is)| (was - is).abs() > 0.5);
            assert!(
                !changed,
                "{from:?} {to:?} {other:?} {width}: {was:?} {is:?}"
            );
        }
    }

    #[test]
    fn side_by_side_the_list_is_no_page_of_its_own() {
        const CASES: [(f32, Page, Page); 4] = [
            (PHONE, Threads, Threads),
            (UPRIGHT, Threads, Thread),
            (ON_ITS_SIDE, Threads, Thread),
            (ON_ITS_SIDE, Files, Files),
        ];
        for (width, asked, opened) in CASES {
            let mut stage = Stage::resting(Code, 0, width);
            stage.open(asked, start(width));
            assert_eq!(stage.opened(), opened, "{asked:?} at {width}");
        }
    }

    #[test]
    fn a_path_knows_its_level_and_can_be_left_from_anywhere() {
        const CASES: [(u16, u16); 5] = [(0, 1), (1, 0), (3, 0), (0, 3), (2, 2)];
        for (from, to) in CASES {
            let moment = start(PHONE);
            let mut stage = Stage::resting(Threads, from, PHONE);
            assert_eq!(stage.level(), from);
            stage.open_level(to, moment);
            assert_eq!(stage.level(), to);
            let levels = stage.scene(at_rest(moment)).levels;
            assert_eq!(levels.first().map(|place| place.level), Some(to));
            assert_eq!(levels.len(), 1, "{from} to {to}");
        }
    }

    #[test]
    fn a_level_that_is_still_leaving_stays_in_sight() {
        let began = start(PHONE);
        let mut stage = Stage::resting(Threads, 2, PHONE);
        stage.open_level(0, began);
        let moment = later(began, 60);
        let before = stage.scene(moment).levels;
        stage.open_level(1, moment);
        let after = stage.scene(moment).levels;
        assert_eq!(before.last().map(|place| place.level), Some(2));
        let jumps = before.iter().zip(&after).any(|(was, is)| {
            let is_same = was.level == is.level;
            !is_same || (was.x - is.x).abs() > 0.05
        });
        assert!(
            !jumps && before.len() == after.len(),
            "{before:?} {after:?}"
        );
    }

    #[test]
    fn the_strip_swings_like_the_desktops_and_shuts_again() {
        let began = start(PHONE);
        let mut stage = Stage::resting(Threads, 0, PHONE);
        stage.open_strip(began);
        assert!(stage.shows_strip() && stage.is_moving(later(began, 50)));
        let peak = (0..500)
            .map(|milliseconds| stage.scene(later(began, milliseconds)).push)
            .fold(0.0, f32::max);
        assert!(peak > STRIP_WIDTH && peak < STRIP_WIDTH * 1.05, "{peak}");
        stage.shut_strip(at_rest(began));
        assert!(!stage.shows_strip());
        assert_eq!(stage.scene(at_rest(at_rest(began))).push, 0.0);
    }

    #[test]
    fn with_reduced_motion_nothing_slides() {
        let moment = reduced(start(PHONE));
        let mut stage = Stage::resting(Threads, 0, PHONE);
        stage.open(Code, moment);
        stage.open_level(2, moment);
        stage.open_strip(moment);
        assert!(!stage.is_moving(moment));
        let scene = stage.scene(moment);
        assert_eq!((scene.push, place(&scene, Code).x), (88.0, 88.0));
    }
}
