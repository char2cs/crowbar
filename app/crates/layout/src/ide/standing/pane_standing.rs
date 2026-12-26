use protocol::PaneTypeId;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum PaneStanding {
    Chat,
    Settings,
    Ide,
}

impl PaneStanding {
    #[must_use]
    pub fn of(type_id: &PaneTypeId) -> Self {
        if type_id.is_chat() || type_id.is_folder() {
            return Self::Chat;
        }
        if type_id.is_settings() {
            return Self::Settings;
        }
        Self::Ide
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_type_that_is_neither_a_chat_folder_nor_settings_belongs_to_the_ide() {
        let cases = [
            ("core.chat", PaneStanding::Chat),
            ("core.folder", PaneStanding::Chat),
            ("core.settings", PaneStanding::Settings),
            ("core.terminal", PaneStanding::Ide),
            ("ext.git.review", PaneStanding::Ide),
        ];
        for (text, standing) in cases {
            let type_id = PaneTypeId::new(text).unwrap();
            assert_eq!(PaneStanding::of(&type_id), standing, "{text}");
        }
    }
}
