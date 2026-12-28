mod card_source;
mod empty_notice;
mod page_group;
mod page_id;
mod search_entry;
mod title_control;

pub use card_source::CardSource;
pub use empty_notice::EmptyNotice;
pub use page_group::PageGroup;
pub use page_id::PageId;
pub(crate) use search_entry::SearchEntry;
pub use title_control::TitleControl;

use crate::keys::ShortcutGroup;
use crate::schema::block::Block;
use crate::schema::row::Row;
use crate::schema::row::Storage;

#[derive(Debug, Clone, PartialEq)]
pub struct Page {
    pub(crate) id: PageId,
    pub(crate) label: String,
    pub(crate) icon: String,
    pub(crate) group: PageGroup,
    title_control: Option<TitleControl>,
    cards: Option<CardSource>,
    pub(crate) blocks: Vec<Block>,
    pub(crate) index: Vec<SearchEntry>,
}

impl Page {
    #[must_use]
    pub fn icon(&self) -> &str {
        &self.icon
    }

    #[must_use]
    pub fn blocks(&self) -> &[Block] {
        &self.blocks
    }

    pub(crate) fn new(
        id: impl Into<PageId>,
        label: impl Into<String>,
        icon: impl Into<String>,
    ) -> Self {
        Self {
            id: id.into(),
            label: label.into(),
            icon: icon.into(),
            group: PageGroup::default(),
            title_control: None,
            cards: None,
            blocks: Vec::new(),
            index: Vec::new(),
        }
    }

    #[must_use]
    pub(crate) fn in_group(
        mut self,
        group: PageGroup,
    ) -> Self {
        self.group = group;
        self
    }

    pub fn group(&self) -> PageGroup {
        self.group
    }

    #[must_use]
    pub(crate) fn titled_with(
        mut self,
        control: TitleControl,
    ) -> Self {
        self.title_control = Some(control);
        self
    }

    #[must_use]
    pub fn title_control(&self) -> Option<&TitleControl> {
        self.title_control.as_ref()
    }

    #[must_use]
    pub(crate) fn informed_by(
        mut self,
        cards: CardSource,
    ) -> Self {
        self.cards = Some(cards);
        self
    }

    #[must_use]
    pub fn cards(&self) -> Option<&CardSource> {
        self.cards.as_ref()
    }

    #[must_use]
    pub(crate) fn block(
        mut self,
        block: impl Into<Block>,
    ) -> Self {
        self.blocks.push(block.into());
        self
    }

    #[must_use]
    pub(crate) fn indexed(
        mut self,
        entries: impl IntoIterator<Item = SearchEntry>,
    ) -> Self {
        self.index.extend(entries);
        self
    }

    pub fn rows(&self) -> impl Iterator<Item = &Row> {
        self.blocks.iter().flat_map(|block| match block {
            Block::Section(section) => section.rows.as_slice(),
            _ => &[],
        })
    }

    #[must_use]
    pub fn stored_elsewhere(
        &self,
        row: &Row,
    ) -> Option<Storage> {
        let home = self.group.home()?;
        row.stored_in().filter(|stored| *stored != home)
    }

    pub(crate) fn shortcut_groups(&self) -> impl Iterator<Item = &ShortcutGroup> {
        self.blocks.iter().filter_map(|block| match block {
            Block::Shortcuts(group) => Some(group),
            _ => None,
        })
    }

    pub fn id(&self) -> &PageId {
        &self.id
    }

    pub fn label(&self) -> &str {
        &self.label
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::block::Section;

    #[test]
    fn blocks_append_in_order() {
        let page = Page::new("git", "Git", "git-branch")
            .block(Section::new("One"))
            .block(Section::new("Two"));
        assert_eq!((page.id().as_str(), page.label()), ("git", "Git"));
        assert_eq!(page.icon, "git-branch");
        assert_eq!(page.group(), PageGroup::Client);
        let moved = page.clone().in_group(PageGroup::Engine);
        assert_eq!(moved.group(), PageGroup::Engine);
        assert_eq!(page.blocks.len(), 2);
    }

    type Away = [Option<Storage>; 3];

    const AWAY: &[(PageGroup, Away)] = &[
        (PageGroup::Client, [None, Some(Storage::Host), None]),
        (PageGroup::Engine, [Some(Storage::App), None, None]),
        (PageGroup::Extensions, [None, None, None]),
    ];

    #[test]
    fn a_row_is_stored_elsewhere_only_when_its_page_group_keeps_its_settings_in_another_place() {
        use crate::schema::block::{Action, ButtonSpec};
        use crate::schema::control::Control;
        let held = |key: &str| Row::new(key, key, Control::switch());
        let press = ButtonSpec::new("Go", Action::backend("go"));
        let rows = [
            held("app"),
            held("host").host_stored(),
            Row::new("button", "Button", Control::Button(press)),
        ];
        for (group, expected) in AWAY {
            let page = Page::new("p", "P", "gear").in_group(*group);
            let found = rows.each_ref().map(|row| page.stored_elsewhere(row));
            assert_eq!(found, *expected, "{group:?}");
        }
    }

    #[test]
    fn a_page_has_a_title_control_and_cards_only_when_given() {
        let bare = Page::new("git", "Git", "git-branch");
        assert_eq!((bare.title_control(), bare.cards()), (None, None));
        let switch = TitleControl::ExtensionSwitch("git".to_owned());
        let cards = CardSource::Extension("git".to_owned());
        let page = bare.titled_with(switch.clone()).informed_by(cards.clone());
        assert_eq!(page.title_control(), Some(&switch));
        assert_eq!(page.cards(), Some(&cards));
    }

    #[test]
    fn rows_and_shortcut_groups_are_found_across_blocks() {
        use crate::keys::ShortcutGroup;
        use crate::schema::control::Control;
        use crate::schema::row::Row;
        let page = Page::new("p", "P", "gear")
            .block(Section::new("A").row(Row::new("a", "A", Control::switch())))
            .block(ShortcutGroup::new("G", "overrides"))
            .block(Section::new("B").row(Row::new("b", "B", Control::switch())));
        let keys: Vec<&str> = page.rows().map(|row| row.key().as_str()).collect();
        assert_eq!(keys, ["a", "b"]);
        assert_eq!(page.shortcut_groups().count(), 1);
    }
}
