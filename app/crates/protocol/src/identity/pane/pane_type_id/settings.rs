use crate::identity::pane::pane_type_id::PaneTypeId;

impl PaneTypeId {
    pub const SETTINGS: &'static str = "core.settings";

    #[must_use]
    pub fn is_settings(&self) -> bool {
        self.as_str() == Self::SETTINGS
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_settings_type_is_settings() {
        assert_eq!(
            PaneTypeId::SETTINGS,
            "core.settings",
            "the settings type's text"
        );
        let cases = [
            ("core.settings", true),
            ("core.chat", false),
            ("ext.git.settings", false),
        ];
        for (text, settings) in cases {
            assert_eq!(
                PaneTypeId::new(text).unwrap().is_settings(),
                settings,
                "{text}"
            );
        }
    }
}
