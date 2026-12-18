use std::time::{Duration, Instant};

use ui::Motion;

use crate::flip_board::activity::Activity;
use crate::flip_board::board_run::BoardRun;
use crate::flip_board::field::dot::{BLOCK, Dot, goal};
use crate::flip_board::field::lit::Lit;
use crate::flip_board::field::tone::Tone;
use crate::flip_board::field::wave::Wave;

pub(crate) const ROWS: u32 = 13;

const FLIP: Duration = Duration::from_millis(180);
const LONGEST_FRAME: Duration = Duration::from_millis(50);
const COLUMN_DELAY: Duration = Duration::from_millis(28);
const ROW_DELAY: Duration = Duration::from_millis(8);

pub(crate) fn columns(total: u32) -> u32 {
    total.saturating_mul(BLOCK)
}

pub(crate) fn advance(
    value: f32,
    lit: Lit,
    elapsed: Duration,
) -> f32 {
    let turned = elapsed.min(LONGEST_FRAME).as_secs_f32() / FLIP.as_secs_f32();
    let moved = match lit {
        Lit::Lit => value + turned,
        Lit::Dark => value - turned,
    };
    moved.clamp(0.0, 1.0)
}

fn reached(
    lit: Lit,
    (column, row): (u32, u32),
    age: Duration,
) -> Lit {
    if age > COLUMN_DELAY * column + ROW_DELAY * row {
        return lit;
    }
    Lit::Dark
}

pub(crate) type Drawn = (Tone, f32);

fn turned(
    value: f32,
    (dot, cell): (Dot, (u32, u32)),
    clock: Option<(Duration, Duration)>,
) -> f32 {
    let Some((age, frame)) = clock else {
        return dot.lit.rest();
    };
    advance(value, reached(dot.lit, cell, age), frame)
}

#[derive(Debug, Default)]
pub(crate) struct DotField {
    values: Vec<f32>,
    born: Option<Instant>,
    last: Option<Instant>,
}

impl DotField {
    pub(crate) fn step(
        &mut self,
        (total, state): (u32, (u32, BoardRun)),
        (now, motion): (Instant, Motion),
    ) -> (Vec<Drawn>, Activity) {
        let age = now.duration_since(*self.born.get_or_insert(now));
        let frame = now.duration_since(self.last.replace(now).unwrap_or(now));
        let clock = (!motion.is_reduced()).then_some((age, frame));
        let wave = clock.map_or(Wave::Still, |(age, _)| Wave::At(age));
        let cells = (0..columns(total)).flat_map(|column| (0..ROWS).map(move |row| (column, row)));
        self.values.resize(cells.clone().count(), 0.0);
        let mut turning = clock.is_some() && state.1 == BoardRun::Running;
        let dots = cells.zip(&mut self.values).map(|(cell, value)| {
            let dot = goal(cell, state, wave);
            *value = turned(*value, (dot, cell), clock);
            turning |= (*value - dot.lit.rest()).abs() > f32::EPSILON;
            (dot.tone, *value)
        });
        let dots = dots.collect();
        if turning {
            return (dots, Activity::Moving);
        }
        (dots, Activity::Settled)
    }
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use super::*;

    const FRAME: Duration = Duration::from_millis(50);
    const LONG_ENOUGH: u32 = 100;

    type Turn = (f32, Lit, u64, f32);

    #[test]
    fn a_dot_turns_over_180_ms_and_at_most_50_ms_a_frame() {
        const CASES: &[Turn] = &[
            (0.0, Lit::Lit, 18, 0.1),
            (0.0, Lit::Lit, 500, 50.0 / 180.0),
            (0.05, Lit::Dark, 18, 0.0),
        ];
        for &(value, lit, millis, expected) in CASES {
            let turned = advance(value, lit, Duration::from_millis(millis));
            assert!((turned - expected).abs() < 1e-6, "{value} {lit:?} {turned}");
        }
    }

    fn played(
        field: &mut DotField,
        run: BoardRun,
        motion: Motion,
    ) -> (Vec<Drawn>, Activity) {
        let start = Instant::now();
        let frames = std::iter::successors(Some(start), |at| Some(*at + FRAME));
        let drawn = frames.take(LONG_ENOUGH as usize);
        drawn.fold((Vec::new(), Activity::Moving), |_, now| {
            field.step((5, (1, run)), (now, motion))
        })
    }

    #[test]
    fn a_failed_board_settles_and_a_running_one_keeps_moving() {
        const CASES: &[(BoardRun, Activity)] = &[
            (BoardRun::Failed, Activity::Settled),
            (BoardRun::Running, Activity::Moving),
        ];
        for &(run, expected) in CASES {
            let (_, activity) = played(&mut DotField::default(), run, Motion::default());
            assert_eq!(activity, expected, "{run:?}");
        }
    }

    #[test]
    fn a_dot_waits_for_its_place_before_it_turns_on() {
        let mut field = DotField::default();
        let start = Instant::now();
        let board = (5, (1, BoardRun::Failed));
        field.step(board, (start, Motion::default()));
        let (dots, _) = field.step(board, (start + FRAME, Motion::default()));
        let first = dots.first().expect("a dot").1;
        let below = dots.get(12).expect("the foot of the first column").1;
        assert!(first > 0.0, "turning");
        assert!(below.abs() < f32::EPSILON, "still waiting: {below}");
    }

    #[test]
    fn with_reduced_motion_the_board_is_drawn_at_once() {
        let mut field = DotField::default();
        let board = (5, (1, BoardRun::Running));
        let (dots, activity) = field.step(board, (Instant::now(), Motion::reduced()));
        let lit = dots.iter().filter(|(_, value)| *value > 0.5).count();
        assert_eq!(lit, 2 * 7 * 13, "the done and the running block");
        assert_eq!(activity, Activity::Settled);
    }
}
