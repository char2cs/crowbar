use settings::{EXTENSION_RECORDS, EXTENSION_SAFE_MODE, ExtensionSection};

use crate::extensions::Row;
use crate::extensions::declaration::settings_lists;

pub(super) enum Source<'a> {
    Overview,
    SafeMode,
    Section(ExtensionSection, &'a str),
}

impl<'a> Source<'a> {
    pub(super) fn of(source: &'a str) -> Option<Self> {
        match source {
            EXTENSION_RECORDS => return Some(Self::Overview),
            EXTENSION_SAFE_MODE => return Some(Self::SafeMode),
            _ => {},
        }
        let (name, extension) = source.split_once(':')?;
        [
            ExtensionSection::Header,
            ExtensionSection::Permissions,
            ExtensionSection::Activity,
        ]
        .into_iter()
        .find(|section| section.source("").strip_suffix(':') == Some(name))
        .map(|section| Self::Section(section, extension))
    }
}

pub(super) fn section_records(
    section: ExtensionSection,
    rows: &[Row],
    id: &str,
) -> Vec<settings::Record> {
    let Some(row) = rows.iter().find(|row| row.id == id) else {
        return Vec::new();
    };
    match section {
        ExtensionSection::Header => settings_lists::header(row),
        ExtensionSection::Permissions => settings_lists::permissions(row),
        ExtensionSection::Activity => settings_lists::activity(row),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_extension_list_is_recognised_by_its_source_name() {
        let header = ExtensionSection::Header.source("dw");
        assert!(matches!(
            Source::of(EXTENSION_RECORDS),
            Some(Source::Overview)
        ));
        assert!(matches!(
            Source::of(EXTENSION_SAFE_MODE),
            Some(Source::SafeMode)
        ));
        assert!(matches!(
            Source::of(&header),
            Some(Source::Section(ExtensionSection::Header, "dw"))
        ));
        assert!(Source::of("hosts").is_none());
        assert!(Source::of("other:dw").is_none());
    }
}
