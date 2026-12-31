use sheet::Scheme;
use ui::ThemeMode;

pub const MODES: [(Scheme, ThemeMode); 3] = [
    (Scheme::Light, ThemeMode::Light),
    (Scheme::Dark, ThemeMode::Dark),
    (Scheme::Auto, ThemeMode::System),
];

#[must_use]
pub fn scheme_of(mode: ThemeMode) -> Scheme {
    let known = MODES.iter().find(|(_, listed)| *listed == mode);
    known.map_or(Scheme::Auto, |(scheme, _)| *scheme)
}

#[must_use]
pub fn mode_of(scheme: Scheme) -> ThemeMode {
    let known = MODES.iter().find(|(listed, _)| *listed == scheme);
    known.map_or_default(|(_, mode)| *mode)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_scheme_is_a_mode_of_the_desktop_and_back() {
        for (scheme, name) in [
            (Scheme::Light, "light"),
            (Scheme::Dark, "dark"),
            (Scheme::Auto, "system"),
        ] {
            let mode = mode_of(scheme);
            assert_eq!(mode.name(), name);
            assert_eq!(scheme_of(mode), scheme);
        }
    }
}
