#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ExtensionSection {
    Trouble,
    Notices,
    Approval,
    Permissions,
    Uninstall,
}

impl ExtensionSection {
    pub const ALL: [Self; 5] = [
        Self::Trouble,
        Self::Notices,
        Self::Approval,
        Self::Permissions,
        Self::Uninstall,
    ];

    pub fn source(
        self,
        extension: &str,
    ) -> String {
        let name = match self {
            Self::Trouble => "extension-trouble",
            Self::Notices => "extension-notices",
            Self::Approval => "extension-approval",
            Self::Permissions => "extension-permissions",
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
            "extension-approval:git",
            "extension-permissions:git",
            "extension-uninstall:git",
        ];
        assert_eq!(
            ExtensionSection::ALL.map(|section| section.source("git")),
            named
        );
    }
}
