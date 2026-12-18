use std::time::Duration;

use crate::flip_board::field::lit::Lit;

const ACROSS: f32 = 0.6;
const DOWN: f32 = 0.5;
const PACE: f32 = 0.26;
const CREST: f32 = 0.15;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Wave {
    Still,
    At(Duration),
}

impl Wave {
    pub(crate) fn over(
        self,
        (x, row): (u32, u32),
    ) -> Lit {
        let Self::At(age) = self else {
            return Lit::Lit;
        };
        let counted = |at: u32| f32::from(u16::try_from(at).unwrap_or(u16::MAX));
        let phase = counted(x) * ACROSS + counted(row) * DOWN - age.as_secs_f32() / PACE;
        if phase.sin() > CREST {
            return Lit::Lit;
        }
        Lit::Dark
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_wave_moves_with_time_and_a_still_one_lights_everything() {
        const CASES: &[(Wave, Lit)] = &[
            (Wave::Still, Lit::Lit),
            (Wave::At(Duration::ZERO), Lit::Dark),
            (Wave::At(Duration::from_millis(1000)), Lit::Lit),
        ];
        for &(wave, lit) in CASES {
            assert_eq!(wave.over((0, 0)), lit, "{wave:?}");
        }
    }
}
