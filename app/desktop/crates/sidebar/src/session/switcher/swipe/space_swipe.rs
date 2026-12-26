pub(super) mod swipe_sample;
pub(super) mod swipe_step;

use crate::session::switcher::swipe::slide_direction::SlideDirection;
use crate::session::switcher::swipe::space_swipe::swipe_sample::SwipeSample;
use crate::session::switcher::swipe::space_swipe::swipe_step::SwipeStep;

const TRAVEL_PER_SPACE: f32 = 200.0;
const COMMIT_PROGRESS: f32 = 0.25;
const FLICK_PROGRESS: f32 = 0.08;
const FLICK_STEP: f32 = 32.0;

#[derive(Debug, Default)]
pub struct SpaceSwipe {
    armed: bool,
    swallowing: bool,
    tracked: Option<(f32, f32)>,
}

impl SpaceSwipe {
    pub fn is_tracking(&self) -> bool {
        self.tracked.is_some()
    }

    pub fn feed(
        &mut self,
        sample: SwipeSample,
    ) -> SwipeStep {
        match sample {
            SwipeSample::Began { dx, dy } => self.began((dx, dy)),
            SwipeSample::Moved { dx, dy } => self.moved((dx, dy)),
            SwipeSample::Ended => self.ended(),
            SwipeSample::Cancelled => self.cancelled(),
        }
    }

    fn began(
        &mut self,
        delta: (f32, f32),
    ) -> SwipeStep {
        let stale = self.tracked.take();
        (self.armed, self.swallowing) = (true, false);
        match stale {
            Some((travel, _)) => SwipeStep::Revert {
                progress: progress_of(travel),
            },
            None => self.moved(delta),
        }
    }

    fn moved(
        &mut self,
        (dx, dy): (f32, f32),
    ) -> SwipeStep {
        if let Some(tracked) = self.tracked {
            return self.travel(tracked, dx);
        }
        let sideways = dx.abs() > dy.abs();
        let locks = self.armed && dx.abs() + dy.abs() > 0.0;
        self.armed &= !locks;
        if locks && sideways {
            return self.travel((0.0, 0.0), dx);
        }
        if self.swallowing && sideways {
            return SwipeStep::Swallow;
        }
        SwipeStep::Pass
    }

    fn travel(
        &mut self,
        (travel, last): (f32, f32),
        dx: f32,
    ) -> SwipeStep {
        let travel = travel - dx;
        let last = Some(-dx).filter(|step| step.abs() > 0.0).unwrap_or(last);
        let (direction, progress) = (direction_of(travel), progress_of(travel));
        if progress >= 1.0 {
            (self.tracked, self.swallowing) = (None, true);
            return commit(direction, progress);
        }
        self.tracked = Some((travel, last));
        SwipeStep::Track {
            direction,
            progress,
        }
    }

    fn ended(&mut self) -> SwipeStep {
        self.armed = false;
        let Some((travel, last)) = self.tracked.take() else {
            return self.idle();
        };
        self.swallowing = true;
        let (direction, progress) = (direction_of(travel), progress_of(travel));
        let flicked = progress > FLICK_PROGRESS && last * direction.sign() > FLICK_STEP;
        if progress >= COMMIT_PROGRESS || flicked {
            return commit(direction, progress);
        }
        SwipeStep::Revert { progress }
    }

    fn cancelled(&mut self) -> SwipeStep {
        self.armed = false;
        let Some((travel, _)) = self.tracked.take() else {
            return self.idle();
        };
        SwipeStep::Revert {
            progress: progress_of(travel),
        }
    }

    fn idle(&self) -> SwipeStep {
        if self.swallowing {
            return SwipeStep::Swallow;
        }
        SwipeStep::Pass
    }
}

fn commit(
    direction: SlideDirection,
    progress: f32,
) -> SwipeStep {
    SwipeStep::Commit {
        direction,
        progress,
    }
}

fn direction_of(travel: f32) -> SlideDirection {
    if travel < 0.0 {
        return SlideDirection::Backward;
    }
    SlideDirection::Forward
}

fn progress_of(travel: f32) -> f32 {
    (travel.abs() / TRAVEL_PER_SPACE).min(1.0)
}

#[cfg(test)]
mod tests {
    use super::*;

    use SlideDirection::{Backward, Forward};
    use SwipeSample::{Cancelled, Ended};

    type Case = (&'static str, &'static [SwipeSample], SwipeStep);

    const fn began() -> SwipeSample {
        SwipeSample::Began { dx: 0.0, dy: 0.0 }
    }

    const fn moved(dx: f32) -> SwipeSample {
        SwipeSample::Moved { dx, dy: 0.0 }
    }

    const fn committed(
        direction: SlideDirection,
        progress: f32,
    ) -> SwipeStep {
        SwipeStep::Commit {
            direction,
            progress,
        }
    }

    const fn revert(progress: f32) -> SwipeStep {
        SwipeStep::Revert { progress }
    }

    const CASES: &[Case] = &[
        (
            "a quarter",
            &[began(), moved(-50.0), Ended],
            committed(Forward, 0.25),
        ),
        (
            "short of it",
            &[began(), moved(-10.0), moved(-10.0), moved(-10.0), Ended],
            revert(0.15),
        ),
        (
            "a flick",
            &[began(), moved(-40.0), Ended],
            committed(Forward, 0.2),
        ),
        (
            "the other way",
            &[began(), moved(50.0), Ended],
            committed(Backward, 0.25),
        ),
        (
            "a whole space commits before the lift",
            &[began(), moved(-200.0)],
            committed(Forward, 1.0),
        ),
        (
            "nothing more after that",
            &[began(), moved(-200.0), moved(-30.0)],
            SwipeStep::Swallow,
        ),
        (
            "momentum after the lift",
            &[began(), moved(-50.0), Ended, moved(-30.0)],
            SwipeStep::Swallow,
        ),
        ("no start", &[moved(-90.0)], SwipeStep::Pass),
        (
            "locked vertical",
            &[
                began(),
                SwipeSample::Moved {
                    dx: -3.0,
                    dy: -20.0,
                },
                moved(-80.0),
            ],
            SwipeStep::Pass,
        ),
        (
            "restarted by the system",
            &[began(), moved(-60.0), began()],
            revert(0.3),
        ),
        (
            "cancelled",
            &[began(), moved(-60.0), Cancelled],
            revert(0.3),
        ),
        (
            "tracking, retargeted past the start",
            &[began(), moved(-30.0), moved(50.0)],
            SwipeStep::Track {
                direction: Backward,
                progress: 0.1,
            },
        ),
        (
            "a start that already moves",
            &[SwipeSample::Began { dx: -50.0, dy: 0.0 }, Ended],
            committed(Forward, 0.25),
        ),
    ];

    #[test]
    fn each_gesture_ends_in_its_step() {
        for (name, samples, wanted) in CASES {
            let mut swipe = SpaceSwipe::default();
            let last = samples.iter().map(|sample| swipe.feed(*sample)).last();
            assert_eq!(last, Some(*wanted), "{name}");
        }
    }
}
