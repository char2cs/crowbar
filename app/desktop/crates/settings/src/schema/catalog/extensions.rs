mod command_spec;
mod extension_page;
mod extension_section;
mod extension_spec;
mod setting_kind;
mod setting_spec;

pub use extension_section::ExtensionSection;
pub use extension_spec::ExtensionSpec;
pub use setting_kind::SettingKind;
pub use setting_spec::SettingSpec;

use crate::schema::BannerBlock;
use crate::schema::Heading;
use crate::schema::ListBlock;
use crate::schema::Page;
use crate::schema::PageGroup;

pub(in crate::schema::catalog) const EXTENSIONS: &str = "extensions";

pub(in crate::schema::catalog) const SAFE_MODE: &str = "extensions-safe-mode";

const TITLE: &str = "All extensions";

pub(super) fn pages(extensions: &[ExtensionSpec]) -> Vec<Page> {
    std::iter::once(overview())
        .chain(extensions.iter().map(extension_page::page))
        .collect()
}

fn overview() -> Page {
    Page::new(EXTENSIONS, TITLE, "books")
        .in_group(PageGroup::Extensions)
        .block(BannerBlock::new(SAFE_MODE))
        .block(Heading::new(
            "Extensions you install add their settings here, one page each",
        ))
        .block(ListBlock::new(EXTENSIONS, "No extensions yet").states(
            "Loading extensions…",
            "Crowbar could not load the extensions — it could not reach the daemon.",
        ))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::Block;

    #[test]
    fn the_overview_lists_the_records_and_each_extension_follows_in_order() {
        let specs = [
            ExtensionSpec::new("git", "Git"),
            ExtensionSpec::new("dw", "Deterministic Workflows"),
        ];
        let pages = pages(&specs);
        let ids: Vec<&str> = pages.iter().map(|page| page.id().as_str()).collect();
        assert_eq!(ids, ["extensions", "extension-git", "extension-dw"]);
        let Some(
            [
                Block::Banner(banner),
                Block::Heading(heading),
                Block::List(list),
            ],
        ) = pages.first().map(Page::blocks)
        else {
            panic!("a heading, then the extension list");
        };
        assert_eq!(banner.source(), SAFE_MODE);
        assert!(heading.description().starts_with("Extensions you install"));
        assert_eq!(
            (list.source(), list.empty()),
            (EXTENSIONS, "No extensions yet")
        );
    }

    #[test]
    fn with_no_extension_only_the_overview_remains() {
        assert_eq!(pages(&[]).len(), 1);
    }
}
