use crate::catalog::extensions::extension_section::ExtensionSection;
use crate::catalog::extensions::extension_spec::ExtensionSpec;
use crate::catalog::extensions::setting_spec::SettingSpec;
use crate::schema::EmptyNotice;
use crate::schema::Heading;
use crate::schema::ListBlock;
use crate::schema::Page;
use crate::schema::PageGroup;
use crate::schema::SearchEntry;
use crate::schema::Section;
use crate::schema::WebviewSection;

const ICON: &str = "books";

pub(super) fn page(spec: &ExtensionSpec) -> Page {
    let header = ListBlock::new(ExtensionSection::Header.source(&spec.id), "Not installed.")
        .states(
            "Loading extension…",
            "Crowbar could not load this extension — it could not reach the daemon.",
        );
    let mut page = Page::new(
        format!("extension-{}", spec.id).as_str(),
        spec.name.as_str(),
        ICON,
    )
    .in_group(PageGroup::Extensions)
    .indexed(spec.settings.iter().map(|setting| entry(spec, setting)))
    .block(header);
    if !spec.reset.is_empty() {
        page = page.block(Heading::new(reset_message(&spec.reset)));
    }
    page = sections(&spec.settings).into_iter().fold(page, Page::block);
    if spec.settings.is_empty() {
        page = page.block(EmptyNotice::new("books", "No settings of its own"));
    }
    if let Some(entry) = &spec.settings_page {
        page = page.block(WebviewSection::new(
            spec.id.as_str(),
            spec.name.as_str(),
            entry.as_str(),
        ));
    }
    page.block(listing(
        spec,
        ExtensionSection::Permissions,
        ("Permissions", "Asks for no permissions."),
    ))
    .block(listing(
        spec,
        ExtensionSection::Activity,
        ("Activity", "Nothing to report."),
    ))
}

fn listing(
    spec: &ExtensionSpec,
    section: ExtensionSection,
    (title, empty): (&str, &str),
) -> ListBlock {
    ListBlock::new(section.source(&spec.id), empty).titled(title)
}

fn reset_message(titles: &[String]) -> String {
    format!(
        "The update changed the type of {}, so they went back to their defaults.",
        titles.join(", ")
    )
}

fn entry(
    spec: &ExtensionSpec,
    setting: &SettingSpec,
) -> SearchEntry {
    SearchEntry::new(
        setting.section.as_str(),
        setting.title.as_str(),
        setting.description.as_str(),
    )
    .keywords(&[spec.name.as_str()])
}

fn sections(settings: &[SettingSpec]) -> Vec<Section> {
    let mut titles: Vec<&str> = Vec::new();
    for setting in settings {
        if !titles.contains(&setting.section.as_str()) {
            titles.push(setting.section.as_str());
        }
    }
    titles
        .into_iter()
        .enumerate()
        .map(|(at, title)| {
            let mut section = Section::new(title);
            section.show_header = at > 0;
            section.rows = settings
                .iter()
                .filter(|setting| setting.section == title)
                .map(SettingSpec::row)
                .collect();
            section
        })
        .collect()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::catalog::extensions::setting_kind::SettingKind;
    use crate::schema::Block;
    use crate::values::Value;

    fn flag(
        key: &str,
        section: &str,
    ) -> SettingSpec {
        SettingSpec::new(key, key, SettingKind::Boolean, Value::Bool(false)).in_section(section)
    }

    fn git() -> ExtensionSpec {
        ExtensionSpec::new("git", "Git")
            .setting(flag("git.a", "Git View"))
            .setting(flag("git.b", "File Tree"))
            .setting(flag("git.c", "Git View"))
    }

    fn shape(block: &Block) -> String {
        match block {
            Block::List(list) => list.source().to_owned(),
            Block::Section(section) => format!("{}:{}", section.title(), section.show_header()),
            _ => "other".to_owned(),
        }
    }

    #[test]
    fn the_page_runs_header_settings_permissions_activity_in_the_extensions_group() {
        let page = page(&git());
        assert_eq!(page.id().as_str(), "extension-git");
        assert_eq!(page.group(), PageGroup::Extensions);
        let shapes: Vec<String> = page.blocks().iter().map(shape).collect();
        assert_eq!(
            shapes,
            [
                "extension-header:git",
                "Git View:false",
                "File Tree:true",
                "extension-permissions:git",
                "extension-activity:git",
            ]
        );
    }

    #[test]
    fn an_extension_without_settings_says_so_between_header_and_permissions() {
        let page = page(&ExtensionSpec::new("dw", "DW"));
        let shapes: Vec<String> = page.blocks().iter().map(shape).collect();
        assert_eq!(
            shapes,
            [
                "extension-header:dw",
                "other",
                "extension-permissions:dw",
                "extension-activity:dw"
            ]
        );
    }

    #[test]
    fn a_declared_settings_page_follows_the_native_rows() {
        let page = page(&git().settings_page("ui/index.html#settings"));
        let kinds: Vec<&str> = page
            .blocks()
            .iter()
            .map(|block| match block {
                Block::Webview(section) => section.entry(),
                _ => "-",
            })
            .collect();
        assert_eq!(kinds, ["-", "-", "-", "ui/index.html#settings", "-", "-"]);
    }

    #[test]
    fn settings_of_one_section_share_it_in_declaration_order() {
        let page = page(&git());
        let keys: Vec<&str> = page.rows().map(|row| row.key().as_str()).collect();
        assert_eq!(keys, ["git.a", "git.c", "git.b"]);
    }

    #[test]
    fn every_setting_is_indexed_under_the_page_by_section_title_and_description() {
        let spec = ExtensionSpec::new("git", "Git").setting(
            SettingSpec::new("git.a", "Dense", SettingKind::Boolean, Value::Bool(false))
                .in_section("Git View")
                .described("Tighter"),
        );
        assert_eq!(
            page(&spec).index,
            [SearchEntry::new("Git View", "Dense", "Tighter").keywords(&["Git"])]
        );
    }

    #[test]
    fn a_reset_setting_is_told_on_the_page_and_nothing_is_told_otherwise() {
        let told = |page: &Page| {
            page.blocks().iter().find_map(|block| match block {
                Block::Heading(heading) => Some(heading.description().to_owned()),
                _ => None,
            })
        };
        assert_eq!(told(&page(&git())), None);
        let reset = git().reset_titles(["Dense".to_owned(), "Wide".to_owned()]);
        assert_eq!(
            told(&page(&reset)).as_deref(),
            Some(
                "The update changed the type of Dense, Wide, so they went back to their defaults."
            )
        );
    }
}
