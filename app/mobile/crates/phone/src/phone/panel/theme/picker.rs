use gradient::{
    Backing, ColorStep, Harmony, PageTurn, Point, SpaceTheme, Texture, ThemeEdit, Touch, pages,
};
use sheet::{Answer, Phase, ThemeStep};

use crate::phone::panel::theme::texture_name::texture_named;

const FIRST_DOT: [f64; 2] = [0.52, 0.68];

#[derive(Debug)]
pub(super) struct Picker {
    pub(super) edit: ThemeEdit,
    pub(super) page: usize,
}

impl Picker {
    pub(super) fn new(
        theme: SpaceTheme,
        backing: Backing,
    ) -> Self {
        Self {
            edit: ThemeEdit::new(theme, backing),
            page: 0,
        }
    }

    pub(super) fn follow(
        &mut self,
        theme: SpaceTheme,
        backing: Backing,
    ) {
        let is_held = self.edit.unsaved().is_some();
        if !is_held {
            self.edit = ThemeEdit::new(theme, backing);
        }
    }

    pub(super) fn hear(
        &mut self,
        answer: &Answer,
    ) -> Option<SpaceTheme> {
        match answer {
            Answer::MoveDot { dot, at, phase } => {
                let spot = Point::at_share([f64::from(at.x), f64::from(at.y)]);
                let dot = usize::try_from(*dot).ok()?;
                let dot = self.taken_by(dot);
                self.led(*phase, |theme| theme.field_mut().drag(dot, spot))
            },
            Answer::SetStrength { strength, phase } => {
                let strength = f64::from(*strength);
                self.led(*phase, |theme| theme.set_opacity(strength))
            },
            Answer::SetDepth { depth, phase } => {
                let step = nearest_step(*depth);
                self.led(*phase, |theme| theme.texture_mut().step_to(step))
            },
            Answer::PickTexture { texture } => {
                let kind = texture_named(texture)?;
                self.picked(|theme| theme.texture_mut().become_kind(kind))
            },
            Answer::PickSwatch { swatch } => self.pick_swatch(*swatch),
            Answer::StepTheme { step } => self.step(*step),
            Answer::Closed { .. } => self.edit.settle().cloned(),
            _ => None,
        }
    }

    fn taken_by(
        &self,
        dot: usize,
    ) -> usize {
        let harmony = self.edit.theme().field().harmony();
        if harmony == Harmony::Free {
            return dot;
        }
        0
    }

    fn led(
        &mut self,
        phase: Phase,
        change: impl FnOnce(&mut SpaceTheme),
    ) -> Option<SpaceTheme> {
        self.edit.change(Touch::Held, change);
        match phase {
            Phase::Began | Phase::Moved => None,
            Phase::Ended | Phase::Cancelled => self.edit.settle().cloned(),
        }
    }

    fn picked(
        &mut self,
        change: impl FnOnce(&mut SpaceTheme),
    ) -> Option<SpaceTheme> {
        self.led(Phase::Ended, change)
    }

    fn pick_swatch(
        &mut self,
        swatch: u32,
    ) -> Option<SpaceTheme> {
        let place = usize::try_from(swatch).ok()?;
        let preset = pages().get(self.page)?.get(place)?;
        self.picked(|theme| theme.field_mut().apply(preset))
    }

    fn step(
        &mut self,
        step: ThemeStep,
    ) -> Option<SpaceTheme> {
        let color = match step {
            ThemeStep::AddDot if self.edit.theme().color_count() == 0 => {
                let spot = Point::at_share(FIRST_DOT);
                return self.picked(|theme| theme.field_mut().place(spot));
            },
            ThemeStep::AddDot => ColorStep::Add,
            ThemeStep::RemoveDot => ColorStep::Remove,
            ThemeStep::NextHarmony => ColorStep::Harmony,
            ThemeStep::NextSwatches => return self.turn(PageTurn::Forward),
            ThemeStep::PreviousSwatches => return self.turn(PageTurn::Back),
        };
        self.picked(|theme| color.apply(theme))
    }

    fn turn(
        &mut self,
        turn: PageTurn,
    ) -> Option<SpaceTheme> {
        self.page = turn.land(self.page);
        None
    }
}

fn nearest_step(depth: f32) -> u8 {
    let away = |step: &u8| (f32::from(*step) - depth).abs();
    let steps = 0..=Texture::LAST_STEP;
    let nearest = steps.min_by(|one, other| away(one).total_cmp(&away(other)));
    nearest.unwrap_or_default()
}

#[cfg(test)]
mod tests {
    use super::*;

    const THREE: [ThemeStep; 3] = [ThemeStep::AddDot; 3];
    const FREED: [ThemeStep; 3] = [ThemeStep::NextHarmony; 3];

    fn moved_by(
        steps: &[ThemeStep],
        dot: u32,
    ) -> Vec<usize> {
        let mut picker = Picker::new(SpaceTheme::default(), Backing::Opaque);
        for step in steps {
            picker.step(*step);
        }
        let places = |picker: &Picker| -> Vec<Point> {
            let dots = picker.edit.theme().field().dots();
            dots.iter().map(|dot| dot.at()).collect()
        };
        let before = places(&picker);
        let at = sheet::Point { x: 0.3, y: 0.35 };
        let phase = Phase::Moved;
        picker.hear(&Answer::MoveDot { dot, at, phase });
        let pairs = before.iter().zip(places(&picker)).enumerate();
        let moved = pairs.filter(|(_, (old, new))| *old != new);
        moved.map(|(place, _)| place).collect()
    }

    #[test]
    fn each_press_adds_one_dot_with_and_without_a_theme_to_begin_with() {
        let mut theme = SpaceTheme::default();
        for dots in 1..=3 {
            let mut picker = Picker::new(theme, Backing::Opaque);
            theme = picker.step(ThemeStep::AddDot).expect("it changes");
            assert_eq!(theme.color_count(), dots);
        }
    }

    type Case<'a> = (&'a [ThemeStep], u32, &'a [usize]);

    #[test]
    fn a_free_dot_moves_alone_and_a_held_one_lets_the_field_be_pressed() {
        let freed = [THREE, FREED].concat();
        let cases: [Case<'_>; 5] = [
            (&THREE, 0, &[0, 1, 2]),
            (&THREE, 1, &[0, 1, 2]),
            (&THREE, 2, &[0, 1, 2]),
            (&freed, 1, &[1]),
            (&freed, 2, &[2]),
        ];
        for (steps, dot, moved) in cases {
            assert_eq!(moved_by(steps, dot), moved, "{dot} after {steps:?}");
        }
    }

    #[test]
    fn a_depth_lands_on_a_step_of_the_knob() {
        for (depth, step) in [(-3.0, 0), (4.4, 4), (4.6, 5), (99.0, Texture::LAST_STEP)] {
            assert_eq!(nearest_step(depth), step, "{depth}");
        }
    }
}
