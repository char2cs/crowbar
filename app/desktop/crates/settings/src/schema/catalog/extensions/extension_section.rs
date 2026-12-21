#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ExtensionSection {
    Header,
    Permissions,
    Activity,
}

impl ExtensionSection {
    pub fn source(
        self,
        extension: &str,
    ) -> String {
        let name = match self {
            Self::Header => "extension-header",
            Self::Permissions => "extension-permissions",
            Self::Activity => "extension-activity",
        };
        format!("{name}:{extension}")
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_section_names_its_own_record_source_per_extension() {
        let cases = [
            (ExtensionSection::Header, "extension-header:git"),
            (ExtensionSection::Permissions, "extension-permissions:git"),
            (ExtensionSection::Activity, "extension-activity:git"),
        ];
        for (section, source) in cases {
            assert_eq!(section.source("git"), source);
        }
    }
}
