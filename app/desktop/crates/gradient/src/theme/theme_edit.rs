use crate::paint::backdrop::Backing;
use crate::theme::space_theme::SpaceTheme;
use crate::theme::touch::Touch;

#[derive(Debug, Clone, PartialEq)]
pub struct ThemeEdit {
    theme: SpaceTheme,
    backing: Backing,
    is_unsaved: bool,
}

impl ThemeEdit {
    pub fn new(
        theme: SpaceTheme,
        backing: Backing,
    ) -> Self {
        Self {
            theme,
            backing,
            is_unsaved: false,
        }
    }

    pub fn theme(&self) -> &SpaceTheme {
        &self.theme
    }

    pub fn backing(&self) -> Backing {
        self.backing
    }

    pub fn strength(&self) -> f64 {
        let floor = self.backing.opacity_floor();
        let ceiling = self.backing.opacity_ceiling();
        self.theme.opacity().clamp(floor, ceiling)
    }

    pub fn unsaved(&self) -> Option<&SpaceTheme> {
        self.is_unsaved.then_some(&self.theme)
    }

    pub fn change(
        &mut self,
        touch: Touch,
        change: impl FnOnce(&mut SpaceTheme),
    ) -> bool {
        let before = self.theme.clone();
        change(&mut self.theme);
        if self.theme == before {
            return false;
        }
        self.is_unsaved = touch == Touch::Held;
        true
    }

    pub fn follow(
        &mut self,
        theme: SpaceTheme,
    ) -> bool {
        if self.is_unsaved || self.theme == theme {
            return false;
        }
        self.theme = theme;
        true
    }

    pub fn settle(&mut self) -> Option<&SpaceTheme> {
        std::mem::take(&mut self.is_unsaved).then_some(&self.theme)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (Touch, f64, bool, bool);

    #[test]
    fn a_held_change_waits_and_settles_once() {
        const CASES: &[Case] = &[
            (Touch::Held, 0.7, true, true),
            (Touch::LetGo, 0.7, true, false),
            (Touch::Held, 0.5, false, false),
            (Touch::LetGo, 0.5, false, false),
        ];
        for &(touch, strength, changed, waits) in CASES {
            let mut edit = ThemeEdit::new(SpaceTheme::default(), Backing::Opaque);
            let found = edit.change(touch, |theme| theme.set_opacity(strength));
            assert_eq!(found, changed, "{touch:?} {strength}");
            assert_eq!(edit.unsaved().is_some(), waits, "{touch:?} {strength}");
            assert_eq!(edit.settle().is_some(), waits, "{touch:?} {strength}");
            assert_eq!(edit.settle(), None, "{touch:?} {strength}");
        }
    }

    #[test]
    fn a_theme_from_elsewhere_waits_for_the_finger_to_let_go() {
        let mut edit = ThemeEdit::new(SpaceTheme::default(), Backing::Opaque);
        let mut elsewhere = SpaceTheme::default();
        elsewhere.set_opacity(0.4);
        edit.change(Touch::Held, |theme| theme.set_opacity(0.7));
        assert!(!edit.follow(elsewhere.clone()), "held");
        edit.settle();
        assert!(edit.follow(elsewhere.clone()), "taken");
        assert_eq!((edit.theme(), edit.unsaved()), (&elsewhere, None));
        assert!(!edit.follow(elsewhere), "nothing new");
    }

    #[test]
    fn the_strength_stays_within_what_the_backing_can_show() {
        const CASES: &[(Backing, f64, f64)] = &[
            (Backing::Opaque, 0.25, 0.25),
            (Backing::Translucent, 0.25, 0.3),
            (Backing::Translucent, 0.8, 0.8),
        ];
        for &(backing, stored, shown) in CASES {
            let mut theme = SpaceTheme::default();
            theme.set_opacity(stored);
            let found = ThemeEdit::new(theme, backing).strength();
            assert!((found - shown).abs() < 1e-9, "{backing:?}: {found}");
        }
    }
}
