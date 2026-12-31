use settings::LookChoice;
use ui::{FamilyNames, Preferred, Theme};

#[derive(Debug, Default)]
pub struct ChosenLook {
    choice: LookChoice,
    names: FamilyNames,
}

impl ChosenLook {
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

    use super::*;

    #[test]
    fn a_choice_is_taken_once_and_worn_from_then_on() {
        let mode = |mode: &str| LookChoice {
            mode: Some(mode.to_owned()),
            ..LookChoice::default()
        };
        let mut look = ChosenLook::default();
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
