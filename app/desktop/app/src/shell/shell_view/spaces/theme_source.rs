use gradient::SpaceTheme;
use store::StoredTheme;

#[derive(Debug, Clone, PartialEq)]
pub(crate) enum ThemeSource {
    Held(SpaceTheme),
    Picked(SpaceTheme),
    Stored(Option<StoredTheme>),
}

impl ThemeSource {
    pub(crate) fn theme(&self) -> SpaceTheme {
        match self {
            Self::Held(theme) | Self::Picked(theme) => theme.clone(),
            Self::Stored(stored) => stored
                .as_ref()
                .map_or_else(SpaceTheme::default, StoredTheme::read),
        }
    }

    pub(crate) fn is_held(&self) -> bool {
        matches!(self, Self::Held(_))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_held_theme_is_kept_from_web_panes() {
        let theme = SpaceTheme::default();
        let cases = [
            (ThemeSource::Held(theme.clone()), true),
            (ThemeSource::Picked(theme.clone()), false),
            (ThemeSource::Stored(None), false),
        ];
        for (source, held) in cases {
            assert_eq!(source.is_held(), held, "{source:?}");
            assert_eq!(source.theme(), theme, "{source:?}");
        }
    }
}
