pub(crate) mod grip;
pub(crate) mod hold;

use crate::gesture::Gesture;
use crate::gesture::layer::Layer;
use crate::page::Page;
use crate::page::arrangement::Arrangement;
use crate::slide::Slide;
use crate::slide::track::Track;
use crate::stage::drag::grip::Grip;
use crate::stage::drag::hold::Hold;
use crate::stage::moment::Moment;
use crate::stage::{STRIP_WIDTH, Stage};

const STRIP_GIVE: f32 = 0.12;
const STRIP_THROW: f32 = 0.12;
const ONE_BACK: f32 = -1.0;
const ONE_DEEPER: f32 = 1.0;

impl Stage {
    pub fn begin(
        &mut self,
        gesture: Gesture,
        moment: Moment,
    ) {
        self.fit(moment);
        self.skip_pages_that_look_alike(moment);
        let (hold, track) = match gesture {
            Gesture::Back(Layer::Pages) => (Hold::Pages, self.one_page(ONE_BACK, moment)),
            Gesture::Deeper(Layer::Pages) => (Hold::Pages, self.one_page(ONE_DEEPER, moment)),
            Gesture::Back(Layer::Path) => (Hold::Path, self.one_level(ONE_BACK, moment)),
            Gesture::Deeper(Layer::Path) => (Hold::Path, self.one_level(ONE_DEEPER, moment)),
            Gesture::Strip => (Hold::Strip, strip_track()),
            Gesture::NextSpace | Gesture::Search => return,
        };
        self.slide_mut(hold).hold(track, moment.now);
        self.grip = Some(Grip {
            hold,
            travelled: 0.0,
        });
    }

    pub fn follow(
        &mut self,
        travelled: f32,
        moment: Moment,
    ) {
        self.fit(moment);
        let Some(grip) = self.grip else {
            return;
        };
        let points = travelled - grip.travelled;
        let by = points / self.points_in_one((grip.hold, points), moment);
        self.slide_mut(grip.hold).follow(by);
        self.grip = Some(Grip { travelled, ..grip });
    }

    pub fn release(
        &mut self,
        speed: f32,
        moment: Moment,
    ) {
        self.fit(moment);
        let Some(grip) = self.grip.take() else {
            return;
        };
        let speed = speed / self.points_in_one((grip.hold, speed), moment);
        self.slide_mut(grip.hold)
            .release(speed, moment.now, moment.motion);
    }

    fn one_page(
        &self,
        step: f32,
        moment: Moment,
    ) -> Track {
        let first = Arrangement::of(self.width).first_stop();
        let position = self.pages.position(moment.now);
        one_stop((position, step), (first, Page::Files.stop()))
    }

    fn one_level(
        &self,
        step: f32,
        moment: Moment,
    ) -> Track {
        let position = self.path.position(moment.now);
        let deepest = position.ceil().max(self.path.target());
        one_stop((position, step), (0.0, deepest))
    }

    fn slide_mut(
        &mut self,
        hold: Hold,
    ) -> &mut Slide {
        match hold {
            Hold::Pages => &mut self.pages,
            Hold::Path => &mut self.path,
            Hold::Strip => &mut self.strip,
        }
    }

    fn points_in_one(
        &self,
        (hold, points): (Hold, f32),
        moment: Moment,
    ) -> f32 {
        let position = self.pages.position(moment.now);
        match hold {
            Hold::Pages => -Arrangement::of(self.width).travel((position, -points), self.width),
            Hold::Path => -self.place(Page::Threads, moment.now).width(),
            Hold::Strip => STRIP_WIDTH,
        }
    }
}

fn one_stop(
    (position, step): (f32, f32),
    (first, last): (f32, f32),
) -> Track {
    let next = position.round() + step;
    let low = position.floor().min(next).clamp(first, last);
    let high = position.ceil().max(next).clamp(first, last);
    Track::between(low, high)
}

fn strip_track() -> Track {
    Track {
        give: (0.0, STRIP_GIVE),
        throw: STRIP_THROW,
        ..Track::between(0.0, 1.0)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::page::Page::{Code, Files, Thread, Threads};
    use crate::test_support::{
        ON_ITS_SIDE, PHONE, UPRIGHT, each_with, largest_jump, later, place, reduced, start, turned,
    };

    const BACK: Gesture = Gesture::Back(Layer::Pages);
    const DEEPER: Gesture = Gesture::Deeper(Layer::Pages);

    #[test]
    fn a_page_follows_the_finger_point_by_point() {
        let cases = [
            (PHONE, Threads, DEEPER, -1.0, Thread),
            (PHONE, Thread, BACK, 1.0, Thread),
            (PHONE, Code, BACK, 1.0, Code),
            (PHONE, Code, DEEPER, -1.0, Code),
            (PHONE, Files, BACK, 1.0, Code),
            (UPRIGHT, Thread, DEEPER, -1.0, Code),
            (ON_ITS_SIDE, Files, BACK, 1.0, Files),
        ];
        for ((width, opened, gesture, direction, page), points) in
            each_with(cases, [1.0, 60.0, 120.0])
        {
            let moment = start(width);
            let mut stage = Stage::resting(opened, 0, width);
            let before = place(&stage.scene(moment), page).x;
            let toward = points * direction;
            stage.begin(gesture, moment);
            stage.follow(toward / 3.0, moment);
            stage.follow(toward, moment);
            let moved = place(&stage.scene(moment), page).x - before;
            assert!(
                (moved - toward).abs() < 0.05,
                "{page:?} at {width}: {moved}"
            );
        }
    }

    #[test]
    fn speed_and_distance_decide_when_the_finger_lets_go() {
        let cases = [
            (Thread, BACK, 150.0, 0.0, Thread),
            (Thread, BACK, 210.0, 0.0, Threads),
            (Thread, BACK, 40.0, 1100.0, Threads),
            (Thread, BACK, 40.0, 500.0, Thread),
            (Thread, BACK, 300.0, -900.0, Thread),
            (Thread, DEEPER, -40.0, -1100.0, Code),
            (Thread, DEEPER, -400.0, -9000.0, Code),
            (Code, DEEPER, -180.0, 0.0, Files),
            (Files, DEEPER, -180.0, -900.0, Files),
        ];
        for (opened, gesture, travelled, speed, landed) in cases {
            let moment = start(PHONE);
            let mut stage = Stage::resting(opened, 0, PHONE);
            stage.begin(gesture, moment);
            stage.follow(travelled, moment);
            stage.release(speed, moment);
            assert_eq!(stage.opened(), landed, "{opened:?} {travelled} at {speed}");
        }
    }

    #[test]
    fn the_strip_opens_with_the_numbers_of_the_simulation() {
        let mut open = Stage::resting(Threads, 0, PHONE);
        open.open_strip(reduced(start(PHONE)));
        let shut = Stage::resting(Threads, 0, PHONE);
        let cases = [
            (shut, 40.0, 0.0, false),
            (shut, 50.0, 0.0, true),
            (shut, 20.0, 250.0, true),
            (open, -50.0, 0.0, false),
            (open, -40.0, 0.0, true),
            (open, -10.0, -300.0, false),
        ];
        for (mut stage, travelled, speed, opens) in cases {
            let moment = start(PHONE);
            stage.begin(Gesture::Strip, moment);
            stage.follow(travelled, moment);
            stage.release(speed, moment);
            assert_eq!(stage.shows_strip(), opens, "{travelled} at {speed}");
        }
    }

    #[test]
    fn a_finger_that_comes_down_right_after_turning_moves_what_it_sees() {
        let upright = start(UPRIGHT);
        let mut stage = Stage::resting(Threads, 0, UPRIGHT);
        let narrow = turned(upright, PHONE);
        stage.begin(DEEPER, narrow);
        stage.follow(-40.0, narrow);
        stage.release(-1100.0, narrow);
        assert_eq!(stage.opened(), Thread);
    }

    #[test]
    fn a_strip_pulled_too_far_gives_way_a_little() {
        let moment = start(PHONE);
        let mut stage = Stage::resting(Threads, 0, PHONE);
        stage.begin(Gesture::Strip, moment);
        let cases = [(44.0, 44.0), (88.0, 88.0), (188.0, 100.0), (-30.0, 0.0)];
        for (travelled, push) in cases {
            stage.follow(travelled, moment);
            let found = stage.scene(moment).push;
            assert!((found - push).abs() < 0.01, "{found} after {travelled}");
        }
    }

    #[test]
    fn a_slide_caught_half_way_stays_in_the_hand_and_can_turn_round() {
        for width in [PHONE, UPRIGHT] {
            let began = start(width);
            let mut stage = Stage::resting(Thread, 0, width);
            stage.open(Code, began);
            let caught = later(began, 80);
            let before = stage.scene(caught);
            stage.begin(BACK, caught);
            let held = stage.scene(later(caught, 500));
            assert!(largest_jump(&before, &held) < 0.05, "at {width}");
            stage.follow(60.0, caught);
            let moved = place(&stage.scene(caught), Code).x - place(&held, Code).x;
            assert!((moved - 60.0).abs() < 0.05, "{moved} at {width}");
            stage.release(700.0, caught);
            assert_eq!(stage.opened(), Thread);
        }
    }

    #[test]
    fn a_released_page_goes_on_as_fast_as_the_finger_was() {
        const SPEEDS: [f32; 4] = [-800.0, 0.0, 300.0, 1500.0];
        for speed in SPEEDS {
            let moment = start(PHONE);
            let mut stage = Stage::resting(Thread, 0, PHONE);
            stage.begin(BACK, moment);
            stage.follow(200.0, moment);
            let before = place(&stage.scene(moment), Thread).x;
            stage.release(speed, moment);
            assert!((place(&stage.scene(moment), Thread).x - before).abs() < 0.01);
            let pace = -stage.pages.speed(moment.now) * PHONE;
            assert!((pace - speed).abs() < 0.5, "{pace} after {speed}");
        }
    }

    #[test]
    fn a_folder_is_left_with_the_same_drag() {
        for (width, across) in [(PHONE, 402.0), (ON_ITS_SIDE, 360.0)] {
            let moment = start(width);
            let mut stage = Stage::resting(Threads, 3, width);
            stage.begin(Gesture::Back(Layer::Path), moment);
            stage.follow(100.0, moment);
            let levels = stage.scene(moment).levels;
            let top = levels.last().map(|place| (place.level, place.x.round()));
            assert_eq!(top, Some((3, 100.0)), "at {width}");
            stage.release(across, moment);
            assert_eq!(stage.level(), 3);
            stage.begin(Gesture::Back(Layer::Path), moment);
            stage.release(across * 3.0, moment);
            assert_eq!(stage.level(), 2, "at {width}");
        }
    }

    #[test]
    fn a_second_swipe_goes_one_page_further_before_the_first_is_over() {
        let began = start(PHONE);
        let mut stage = Stage::resting(Threads, 0, PHONE);
        stage.open(Thread, began);
        let soon = later(began, 200);
        stage.begin(DEEPER, soon);
        stage.follow(-100.0, soon);
        stage.release(-1200.0, soon);
        assert_eq!(stage.opened(), Code);
    }

    #[test]
    fn with_reduced_motion_a_released_page_is_there_at_once() {
        let moment = reduced(start(PHONE));
        let mut stage = Stage::resting(Thread, 0, PHONE);
        stage.begin(BACK, moment);
        stage.follow(300.0, moment);
        stage.release(0.0, moment);
        assert_eq!(place(&stage.scene(moment), Threads).x, 0.0);
        assert!(!stage.is_moving(moment));
    }

    #[test]
    fn spaces_and_search_are_not_the_stages_to_move() {
        for gesture in [Gesture::NextSpace, Gesture::Search] {
            let moment = start(PHONE);
            let mut stage = Stage::resting(Threads, 0, PHONE);
            let before = stage;
            stage.begin(gesture, moment);
            stage.follow(90.0, moment);
            stage.release(900.0, moment);
            assert_eq!(stage, before, "{gesture:?}");
        }
    }
}
