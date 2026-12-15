use std::time::Instant;

use crate::slot_look::Rotation;
use ui::{Motion, Palette};

pub(crate) type Timing = (Rotation, Instant, Motion);

pub(crate) struct Look<'a> {
    pub(crate) mono: &'static str,
    pub(crate) palette: &'a Palette,
    pub(crate) timing: Option<Timing>,
}

impl<'a> Look<'a> {
    pub(crate) fn new(
        mono: &'static str,
        palette: &'a Palette,
        timing: Option<Timing>,
    ) -> Self {
        Self {
            mono,
            palette,
            timing,
        }
    }
}

#[cfg(test)]
mod tests {
    use ui::{Surface, Theme};

    use super::*;

    #[test]
    fn a_look_carries_the_timing_it_was_given() {
        let theme = Theme::default();
        let palette = theme.palette(Surface::Chrome);
        let timing = (
            Rotation::new(Instant::now()),
            Instant::now(),
            Motion::default(),
        );
        let cases = [Some(timing), None];
        for given in cases {
            let look = Look::new("mono", &palette, given);
            assert_eq!(look.timing.is_some(), given.is_some());
            assert_eq!(look.mono, "mono");
        }
    }
}
