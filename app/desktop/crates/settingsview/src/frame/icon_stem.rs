use ui::IconName;

pub(crate) fn icon_named(stem: &str) -> Option<IconName> {
    IconName::ALL
        .iter()
        .copied()
        .find(|icon| icon.stem() == stem)
}

#[cfg(test)]
mod tests {
    use super::*;
    use settings::{Block, Page, default_schema};

    #[test]
    fn finds_known_stems_only() {
        assert_eq!(icon_named("paint-brush"), Some(IconName::PaintBrush));
        assert_eq!(icon_named("not-an-icon"), None);
    }

    #[test]
    fn every_icon_the_catalog_names_is_embedded() {
        let schema = default_schema().unwrap();
        for page in schema.pages() {
            assert!(icon_named(page.icon()).is_some(), "page {}", page.id());
        }
        let blocks = schema.pages().iter().flat_map(Page::blocks);
        let mut notices = blocks.filter_map(|block| match block {
            Block::Empty(notice) => Some(notice.icon()),
            _ => None,
        });
        assert!(notices.all(|icon| icon_named(icon).is_some()));
    }
}
