use crate::schema::EmptyNotice;
use crate::schema::Heading;
use crate::schema::Page;
use crate::schema::PageGroup;

const TITLE: &str = "All extensions";

pub(super) fn page() -> Page {
    Page::new("extensions", TITLE, "books")
        .in_group(PageGroup::Extensions)
        .block(Heading::new(
            "Extensions you install add their settings here, one page each",
        ))
        .block(EmptyNotice::new("books", "No extensions yet"))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::Block;

    #[test]
    fn an_intro_over_the_empty_notice_and_nothing_to_set() {
        let page = page();
        assert_eq!(page.rows().count(), 0);
        let [Block::Heading(heading), Block::Empty(notice)] = page.blocks() else {
            panic!("a heading, then the notice: {:?}", page.blocks());
        };
        assert!(heading.description().starts_with("Extensions you install"));
        assert_eq!(
            (notice.icon(), notice.title()),
            ("books", "No extensions yet")
        );
    }
}
