use settings::LookChoice;
use ui::{FamilyNames, Preferred, Theme};

#[derive(Debug)]
pub struct ChosenLook {
    choice: LookChoice,
    names: FamilyNames,
}

impl ChosenLook {
    #[must_use]
    pub fn among(drawable: &[&'static str]) -> Self {
        Self {
            choice: LookChoice::default(),
            names: FamilyNames::among(drawable),
        }
    }

    pub fn take(
        &mut self,
        choice: LookChoice,
    ) -> bool {
        let is_new = self.choice != choice;
        self.choice = choice;
        is_new
    }

    pub fn dress(
        &mut self,
        theme: Theme,
    ) -> Theme {
        let choice = &self.choice;
        let preferred = Preferred {
            mode: choice.mode.as_deref(),
            size: choice.size,
            families: choice.families.each_ref().map(Option::as_deref),
        };
        theme.preferring(preferred, &mut self.names)
    }
}

#[cfg(test)]
mod tests {
    use ui::ThemeMode;
    use ui::font::{FAMILIES, HEADING_FAMILY, MONO_FAMILY, UI_FAMILY};

    use super::*;

    fn faced(name: &str) -> LookChoice {
        LookChoice {
            families: [name; 3].map(|name| Some(name.to_owned())),
            ..LookChoice::default()
        }
    }

    #[test]
    fn a_family_that_cannot_be_drawn_gives_our_own() {
        const CASES: [(&str, [&str; 3]); 5] = [
            ("Helvetica", [UI_FAMILY, HEADING_FAMILY, MONO_FAMILY]),
            ("Geist Variable", [UI_FAMILY, HEADING_FAMILY, MONO_FAMILY]),
            ("CalSansUI", [UI_FAMILY; 3]),
            ("Helvetica", [UI_FAMILY, HEADING_FAMILY, MONO_FAMILY]),
            ("Geist Mono Variable", [MONO_FAMILY; 3]),
        ];
        let mut look = ChosenLook::among(&FAMILIES);
        let mut theme = Theme::default();
        for (name, worn) in CASES {
            look.take(faced(name));
            theme = look.dress(theme);
            let found = [
                theme.ui_family(),
                theme.heading_family(),
                theme.mono_family(),
            ];
            assert_eq!(found, worn, "{name}");
        }
    }

    #[test]
    fn a_choice_is_taken_once_and_worn_from_then_on() {
        let mode = |mode: &str| LookChoice {
            mode: Some(mode.to_owned()),
            ..LookChoice::default()
        };
        let mut look = ChosenLook::among(&FAMILIES);
        for (choice, is_new, worn) in [
            (LookChoice::default(), false, ThemeMode::System),
            (mode("dark"), true, ThemeMode::Dark),
            (mode("dark"), false, ThemeMode::Dark),
            (mode("light"), true, ThemeMode::Light),
        ] {
            assert_eq!(look.take(choice), is_new, "{worn:?}");
            assert_eq!(look.dress(Theme::default()).mode(), worn);
        }
    }
}
