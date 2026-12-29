use std::collections::HashSet;

use crate::schema::BannerBlock;
use crate::schema::CardSource;
use crate::schema::EmptyNotice;
use crate::schema::Heading;
use crate::schema::ListBlock;
use crate::schema::Page;
use crate::schema::PageGroup;
use crate::schema::PageId;
use crate::schema::SearchEntry;
use crate::schema::Section;
use crate::schema::TitleControl;
use crate::schema::WebviewSection;
use crate::schema::catalog::extensions::extension_section::ExtensionSection;
use crate::schema::catalog::extensions::extension_spec::ExtensionSpec;
use crate::schema::catalog::extensions::setting_spec::SettingSpec;

const ICON: &str = "books";
const LOADING: &str = "Loading extension…";
const FAILED: &str = "Crowbar could not load this extension — it could not reach the daemon.";

pub(super) fn page(spec: &ExtensionSpec) -> Page {
    let source = |section: ExtensionSection| section.source(&spec.id);
    let mut page = Page::new(PageId::of_extension(&spec.id), spec.name.as_str(), ICON)
        .in_group(PageGroup::Extensions)
        .titled_with(TitleControl::ExtensionSwitch(spec.id.clone()))
        .informed_by(CardSource::Extension(spec.id.clone()))
        .indexed(spec.settings.iter().map(|setting| entry(spec, setting)))
        .block(BannerBlock::new(source(ExtensionSection::Trouble)))
        .block(ListBlock::quiet(source(ExtensionSection::Notices)).states(LOADING, FAILED));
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
    page.block(
        ListBlock::new(
            source(ExtensionSection::Approval),
            "Asks for no permissions.",
        )
        .titled("Permissions"),
    )
    .block(ListBlock::quiet(source(ExtensionSection::Uninstall)).titled("Uninstall"))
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
    section_titles(settings)
        .into_iter()
        .enumerate()
        .map(|(at, title)| section(settings, title, at))
        .collect()
}

fn section_titles(settings: &[SettingSpec]) -> Vec<&str> {
    let mut seen = HashSet::new();
    settings
        .iter()
        .map(|setting| setting.section.as_str())
        .filter(|title| seen.insert(*title))
        .collect()
}

fn section(
    settings: &[SettingSpec],
    title: &str,
    at: usize,
) -> Section {
    let mut section = Section::new(title);
    section.show_header = at > 0;
    section.rows = settings
        .iter()
        .filter(|setting| setting.section == title)
        .map(SettingSpec::row)
        .collect();
    section
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::Block;
    use crate::schema::catalog::extensions::setting_kind::SettingKind;
    use crate::values::Value;

    type Case = (
        &'static str,
        fn() -> ExtensionSpec,
        fn(&Page) -> Vec<String>,
        &'static [&'static str],
    );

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

    fn bare() -> ExtensionSpec {
        ExtensionSpec::new("dw", "DW")
    }

    fn with_page() -> ExtensionSpec {
        git().settings_page("ui/index.html#settings")
    }

    fn reset() -> ExtensionSpec {
        git().reset_titles(["Dense".to_owned(), "Wide".to_owned()])
    }

    fn dense() -> ExtensionSpec {
        ExtensionSpec::new("git", "Git").setting(
            SettingSpec::new("git.a", "Dense", SettingKind::Boolean, Value::Bool(false))
                .in_section("Git View")
                .described("Tighter"),
        )
    }

    fn shapes(page: &Page) -> Vec<String> {
        page.blocks()
            .iter()
            .map(|block| match block {
                Block::Banner(banner) => banner.source().to_owned(),
                Block::List(list) => list.source().to_owned(),
                Block::Section(section) => format!("{}:{}", section.title(), section.show_header()),
                Block::Webview(section) => section.entry().to_owned(),
                Block::Heading(heading) => heading.description().to_owned(),
                _ => "other".to_owned(),
            })
            .collect()
    }

    fn keys(page: &Page) -> Vec<String> {
        page.rows()
            .map(|row| row.key().as_str().to_owned())
            .collect()
    }

    fn identity(page: &Page) -> Vec<String> {
        vec![
            page.id().as_str().to_owned(),
            format!("{:?}", page.group()),
            format!("{:?}", page.title_control()),
            format!("{:?}", page.cards()),
        ]
    }

    fn index(page: &Page) -> Vec<String> {
        page.index
            .iter()
            .map(|entry| {
                format!(
                    "{}/{}/{}/{}",
                    entry.section,
                    entry.label,
                    entry.description,
                    entry.keywords.join(",")
                )
            })
            .collect()
    }

    const CASES: &[Case] = &[
        (
            "trouble, notices, settings, permissions and uninstall",
            git,
            shapes,
            &[
                "extension-trouble:git",
                "extension-notices:git",
                "Git View:false",
                "File Tree:true",
                "extension-approval:git",
                "extension-uninstall:git",
            ],
        ),
        (
            "no settings says so",
            bare,
            shapes,
            &[
                "extension-trouble:dw",
                "extension-notices:dw",
                "other",
                "extension-approval:dw",
                "extension-uninstall:dw",
            ],
        ),
        (
            "settings page follows the native rows",
            with_page,
            shapes,
            &[
                "extension-trouble:git",
                "extension-notices:git",
                "Git View:false",
                "File Tree:true",
                "ui/index.html#settings",
                "extension-approval:git",
                "extension-uninstall:git",
            ],
        ),
        (
            "sections share rows in declaration order",
            git,
            keys,
            &["git.a", "git.c", "git.b"],
        ),
        (
            "reset settings are told",
            reset,
            shapes,
            &[
                "extension-trouble:git",
                "extension-notices:git",
                "The update changed the type of Dense, Wide, so they went back to their defaults.",
                "Git View:false",
                "File Tree:true",
                "extension-approval:git",
                "extension-uninstall:git",
            ],
        ),
        (
            "identity and group",
            git,
            identity,
            &[
                "extension-git",
                "Extensions",
                "Some(ExtensionSwitch(\"git\"))",
                "Some(Extension(\"git\"))",
            ],
        ),
        (
            "an index entry per setting",
            dense,
            index,
            &["Git View/Dense/Tighter/Git"],
        ),
    ];

    #[test]
    fn the_page_follows_the_extension_spec() {
        for (name, spec, project, want) in CASES {
            assert_eq!(project(&page(&spec())), *want, "{name}");
        }
    }
}
