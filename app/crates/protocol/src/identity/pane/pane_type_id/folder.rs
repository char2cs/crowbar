use crate::identity::pane::pane_type_id::PaneTypeId;

impl PaneTypeId {
    pub const FOLDER: &'static str = "core.folder";

    #[must_use]
    pub fn is_folder(&self) -> bool {
        self.as_str() == Self::FOLDER
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_folder_type_is_a_folder() {
        assert_eq!(PaneTypeId::FOLDER, "core.folder", "the folder type's text");
        let cases = [
            ("core.folder", true),
            ("core.chat", false),
            ("ext.dw.folder", false),
        ];
        for (text, folder) in cases {
            assert_eq!(PaneTypeId::new(text).unwrap().is_folder(), folder, "{text}");
        }
    }
}
