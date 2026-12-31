use crate::foundation::design::theme::scheme::appearance::Appearance;

const LIGHT: &str = "light";
const DARK: &str = "dark";
const SYSTEM: &str = "system";

#[derive(Debug, Clone, Copy, PartialEq, Eq, Hash, Default)]
#[non_exhaustive]
pub enum ThemeMode {
    Light,
    Dark,
    #[default]
    System,
}

impl ThemeMode {
    pub fn named(name: Option<&str>) -> Self {
        match name {
            Some(LIGHT) => Self::Light,
            Some(DARK) => Self::Dark,
            _ => Self::System,
        }
    }

    pub fn name(self) -> &'static str {
        match self {
            Self::Light => LIGHT,
            Self::Dark => DARK,
            Self::System => SYSTEM,
        }
    }

    pub fn resolve(
        self,
        system: Appearance,
    ) -> Appearance {
        match self {
            Self::Light => Appearance::Light,
            Self::Dark => Appearance::Dark,
            Self::System => system,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_mode_is_stored_under_the_name_it_is_read_back_by() {
        for mode in [ThemeMode::System, ThemeMode::Light, ThemeMode::Dark] {
            assert_eq!(ThemeMode::named(Some(mode.name())), mode, "{mode:?}");
        }
        assert_eq!(ThemeMode::named(None), ThemeMode::System);
    }

    #[test]
    fn resolve_follows_system_only_in_system_mode() {
        const CASES: &[(ThemeMode, Appearance, Appearance)] = &[
            (ThemeMode::Light, Appearance::Dark, Appearance::Light),
            (ThemeMode::Dark, Appearance::Light, Appearance::Dark),
            (ThemeMode::System, Appearance::Dark, Appearance::Dark),
            (ThemeMode::System, Appearance::Light, Appearance::Light),
        ];
        for &(mode, system, expected) in CASES {
            assert_eq!(mode.resolve(system), expected, "{mode:?} on {system:?}");
        }
    }
}
