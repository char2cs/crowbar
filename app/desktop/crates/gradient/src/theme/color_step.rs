use crate::theme::space_theme::SpaceTheme;

const FULL: usize = 3;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ColorStep {
    Add,
    Remove,
    Harmony,
}

impl ColorStep {
    pub const ALL: [Self; 3] = [Self::Add, Self::Remove, Self::Harmony];

    pub fn is_possible(
        self,
        colors: usize,
    ) -> bool {
        !matches!(
            (self, colors),
            (_, 0) | (Self::Add, FULL..) | (Self::Harmony, 1)
        )
    }

    pub fn apply(
        self,
        theme: &mut SpaceTheme,
    ) {
        match self {
            Self::Add => theme.field_mut().add(),
            Self::Remove => theme.field_mut().remove_last(),
            Self::Harmony => theme.field_mut().cycle_harmony(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::color::color_dot::Point;

    #[test]
    fn the_colour_count_decides_what_is_possible() {
        const CASES: &[(usize, [bool; 3])] = &[
            (0, [false, false, false]),
            (1, [true, true, false]),
            (2, [true, true, true]),
            (3, [false, true, true]),
            (7, [false, true, true]),
        ];
        for &(colors, possible) in CASES {
            let found = ColorStep::ALL.map(|step| step.is_possible(colors));
            assert_eq!(found, possible, "{colors} colours");
        }
    }

    #[test]
    fn each_step_changes_the_dots() {
        const CASES: &[(ColorStep, usize)] = &[
            (ColorStep::Add, 3),
            (ColorStep::Remove, 1),
            (ColorStep::Harmony, 2),
        ];
        for &(step, count) in CASES {
            let mut theme = SpaceTheme::default();
            theme.field_mut().place(Point::new(300.0, 171.0));
            theme.field_mut().add();
            let before = theme.clone();
            step.apply(&mut theme);
            assert_eq!(theme.color_count(), count, "{step:?}");
            assert_ne!(theme, before, "{step:?}");
        }
    }
}
