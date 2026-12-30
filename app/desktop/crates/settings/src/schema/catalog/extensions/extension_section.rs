#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ExtensionSection {
    Trouble,
    Notices,
    Uninstall,
}

impl ExtensionSection {
    pub const ALL: [Self; 3] = [Self::Trouble, Self::Notices, Self::Uninstall];

    pub fn source(
        self,
        extension: &str,
    ) -> String {
        let name = match self {
            Self::Trouble => "extension-trouble",
            Self::Notices => "extension-notices",
            Self::Uninstall => "extension-uninstall",
        };
        format!("{name}:{extension}")
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_section_names_its_own_record_source_per_extension() {
        let named = [
            "extension-trouble:git",
            "extension-notices:git",
            "extension-uninstall:git",
        ];
        assert_eq!(
            ExtensionSection::ALL.map(|section| section.source("git")),
            named
        );
    }
}
