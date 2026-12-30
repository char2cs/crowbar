use crate::gesture::Gesture;
use crate::gesture::layer::Layer;
use crate::page::Page;
use crate::page::arrangement::Arrangement;
use crate::slide::track::Track;
use crate::slide::ways::Ways;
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
        self.let_go(moment);
        match gesture {
            Gesture::Back(Layer::Pages) => self.hold_a_page(ONE_BACK, moment),
            Gesture::Deeper(Layer::Pages) => self.hold_a_page(ONE_DEEPER, moment),
            Gesture::Back(Layer::Path) => self.hold_a_level(ONE_BACK, moment),
            Gesture::Deeper(Layer::Path) => self.hold_a_level(ONE_DEEPER, moment),
            Gesture::Strip => self.strip.hold(strip_track(), moment.now),
            Gesture::NextSpace | Gesture::Search => {},
        }
    }

    pub fn follow(
        &mut self,
        travelled: f32,
        moment: Moment,
    ) {
        self.fit(moment);
        self.pages.follow(-travelled);
        self.path.follow(-travelled);
        self.strip.follow(travelled);
    }

    pub fn release(
        &mut self,
        speed: f32,
        moment: Moment,
    ) {
        self.fit(moment);
        self.pages.release(-speed, moment.now, moment.motion);
        self.path.release(-speed, moment.now, moment.motion);
        self.strip.release(speed, moment.now, moment.motion);
    }

    fn hold_a_page(
        &mut self,
        step: f32,
        moment: Moment,
    ) {
        self.skip_pages_that_look_alike(moment);
        let first = Arrangement::of(self.width).first_stop();
        let position = self.pages.position(moment.now);
        let limits = one_stop((position, step), (first, Page::Files.stop()));
        let track = Track::between(limits, self.page_ways());
        self.pages.hold(track, moment.now);
    }

    fn hold_a_level(
        &mut self,
        step: f32,
        moment: Moment,
    ) {
        let position = self.path.position(moment.now);
        let deepest = position.ceil().max(self.path.target());
        let limits = one_stop((position, step), (0.0, deepest));
        let track = Track::between(limits, self.level_ways(moment.now));
        self.path.hold(track, moment.now);
    }
}

fn one_stop(
    (position, step): (f32, f32),
    (first, last): (f32, f32),
) -> (f32, f32) {
    let next = position.round() + step;
    let low = position.floor().min(next).clamp(first, last);
    let high = position.ceil().max(next).clamp(first, last);
    (low, high)
}

fn strip_track() -> Track {
    Track {
        give: (0.0, STRIP_GIVE),
        throw: STRIP_THROW,
        ..Track::between((0.0, 1.0), Ways::alike(STRIP_WIDTH))
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::page::Page::{Code, Files, Thread, Threads};
    use crate::scene::Scene;
    use crate::test_support::{
        ON_ITS_SIDE, PHONE, UPRIGHT, at_rest, each_with, largest_jump, later, place, reduced,
        start, turned,
    };

    const BACK: Gesture = Gesture::Back(Layer::Pages);
    const DEEPER: Gesture = Gesture::Deeper(Layer::Pages);
    const OUT: Gesture = Gesture::Back(Layer::Path);

    fn tapped(
        stage: &mut Stage,
        gesture: Gesture,
        moment: Moment,
    ) {
        stage.begin(gesture, moment);
        stage.release(0.0, moment);
    }

    type Told = (Page, u16, bool);
    type Act = (fn(&mut Stage, Moment), Told);

    fn gripped(
        gesture: Gesture,
        travelled: f32,
    ) -> (Stage, Moment) {
        let moment = start(PHONE);
        let mut stage = Stage::resting(Thread, 2, PHONE);
        stage.begin(gesture, moment);
        stage.follow(travelled, moment);
        (stage, moment)
    }

    fn led<const STEPS: usize>(
        stage: &mut Stage,
        way: [f32; STEPS],
        moment: Moment,
    ) {
        for travelled in way {
            stage.follow(travelled, moment);
        }
    }

    fn told(stage: &Stage) -> Told {
        (stage.opened(), stage.level(), stage.shows_strip())
    }

    fn standing(told: Told) -> Scene {
        let (page, level, strip) = told;
        let moment = reduced(start(PHONE));
        let mut stage = Stage::resting(page, level, PHONE);
        if strip {
            stage.open_strip(moment);
        }
        stage.scene(moment)
    }

    #[test]
    fn whatever_happens_while_a_finger_holds_something_everything_comes_to_rest() {
        let holds = [
            (BACK, 150.0),
            (DEEPER, -150.0),
            (OUT, 150.0),
            (Gesture::Strip, 40.0),
        ];
        let acts: [Act; 8] = [
            (|stage, now| stage.open(Code, now), (Code, 2, false)),
            (|stage, now| stage.open_level(0, now), (Thread, 0, false)),
            (|stage, now| stage.open_strip(now), (Thread, 2, true)),
            (|stage, now| stage.shut_strip(now), (Thread, 2, false)),
            (|stage, now| tapped(stage, DEEPER, now), (Thread, 2, false)),
            (|stage, now| tapped(stage, OUT, now), (Thread, 2, false)),
            (
                |stage, now| tapped(stage, Gesture::Strip, now),
                (Thread, 2, false),
            ),
            (
                |stage, now| stage.begin(Gesture::Search, now),
                (Thread, 2, false),
            ),
        ];
        for ((gesture, travelled), (act, expected)) in each_with(holds, acts) {
            let (mut stage, moment) = gripped(gesture, travelled);
            act(&mut stage, moment);
            let rest = at_rest(moment);
            assert_eq!(told(&stage), expected, "{gesture:?}");
            assert!(!stage.is_moving(rest), "{gesture:?} {expected:?}");
            assert_eq!(stage.scene(rest), standing(expected), "{gesture:?}");
        }
    }

    #[test]
    fn the_way_back_is_as_long_as_the_way_out() {
        let holds = each_with([Thread, Code, Files], [(BACK, 1.0), (DEEPER, -1.0)]);
        let ways = each_with(holds, [-100.0, 10.0, 100.0, 300.0]);
        for (((opened, (gesture, side)), back), width) in
            each_with(ways, [PHONE, UPRIGHT, ON_ITS_SIDE])
        {
            let moment = start(width);
            let mut stage = Stage::resting(opened, 0, width);
            stage.begin(gesture, moment);
            let mut direct = stage;
            let way = [300.0, 600.0, 900.0, 200.0, -300.0, -600.0, back];
            led(&mut stage, way.map(|travelled| travelled * side), moment);
            direct.follow(back * side, moment);
            let jump = largest_jump(&direct.scene(moment), &stage.scene(moment));
            assert!(jump < 0.05, "{opened:?} {gesture:?} {back} {width}: {jump}");
        }
    }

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
            (shut, 20.0, 180.0, false),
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
    fn a_folder_caught_on_its_way_to_a_deeper_one_can_still_get_there() {
        let began = start(PHONE);
        let mut stage = Stage::resting(Threads, 0, PHONE);
        stage.open_level(2, began);
        let caught = (0..200).map(|step| later(began, step));
        let mut near = caught.filter(|now| stage.path.position(now.now) > 0.7);
        let caught = near.next().unwrap();
        stage.begin(Gesture::Deeper(Layer::Path), caught);
        stage.release(-3000.0, caught);
        assert_eq!(stage.level(), 2);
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
