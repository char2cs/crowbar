use settings::{EXTENSION_RECORDS, EXTENSION_SAFE_MODE, ExtensionSection, Record};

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
        ExtensionSection::ALL
            .into_iter()
            .find(|section| section.source("").strip_suffix(':') == Some(name))
            .map(|section| Self::Section(section, extension))
    }
}

pub(super) fn section_records(
    section: ExtensionSection,
    row: Option<&Row>,
    host: &str,
) -> Vec<Record> {
    let Some(row) = row else {
        return missing(section).into_iter().collect();
    };
    let one = match section {
        ExtensionSection::Notices => return settings_lists::notices(row),
        ExtensionSection::Permissions => return settings_lists::permissions(row).permissions,
        ExtensionSection::Trouble => settings_lists::trouble(row),
        ExtensionSection::Approval => settings_lists::approval(row),
        ExtensionSection::Uninstall => settings_lists::uninstall(row, host),
    };
    one.into_iter().collect()
}

fn missing(section: ExtensionSection) -> Option<Record> {
    (section == ExtensionSection::Notices).then(|| Record::new("missing", "Not installed."))
}

#[cfg(test)]
mod tests {
    use super::*;

    fn each_extension_list_is_recognised_by_its_source_name() {
        assert!(matches!(
            Source::of(EXTENSION_RECORDS),
            Some(Source::Overview)
        ));
        assert!(matches!(
            Source::of(EXTENSION_SAFE_MODE),
            Some(Source::SafeMode)
        ));
        assert!(Source::of("hosts").is_none());
        assert!(Source::of("other:dw").is_none());
    }
    fn every_section_is_recognised_with_the_extension_it_is_of() {
        let found = ExtensionSection::ALL.map(|section| {
            let source = section.source("dw");
            matches!(Source::of(&source), Some(Source::Section(held, "dw")) if held == section)
        });
        assert_eq!(found, [true; 5]);
    }

    fn a_page_whose_extension_is_gone_says_so_once() {
        let told: Vec<(ExtensionSection, String)> = ExtensionSection::ALL
            .into_iter()
            .flat_map(|section| {
                let records = section_records(section, None, "This Mac");
                let titles = records.into_iter();
                titles.map(move |record| (section, record.title().to_owned()))
            })
            .collect();
        let said = "Not installed.".to_owned();
        assert_eq!(told, [(ExtensionSection::Notices, said)]);
    }
    const CASES: [fn(); 3] = [
        each_extension_list_is_recognised_by_its_source_name,
        every_section_is_recognised_with_the_extension_it_is_of,
        a_page_whose_extension_is_gone_says_so_once,
    ];

    #[test]
    fn each_source_finds_its_list() {
        for case in CASES {
            case();
        }
    }
}
