mod heading;
mod list_block;
mod section;

pub use heading::Heading;
pub use list_block::ListBlock;
pub use section::Section;

use crate::keys::ShortcutGroup;
use crate::schema::button_spec::ButtonSpec;
use crate::schema::empty_notice::EmptyNotice;

#[derive(Debug, Clone, PartialEq)]
pub enum Block {
    Section(Section),
    Heading(Heading),
    Shortcuts(ShortcutGroup),
    List(ListBlock),
    Button(ButtonSpec),
    Empty(EmptyNotice),
}

impl From<Section> for Block {
    fn from(section: Section) -> Self {
        Self::Section(section)
    }
}

impl From<Heading> for Block {
    fn from(heading: Heading) -> Self {
        Self::Heading(heading)
    }
}

impl From<ShortcutGroup> for Block {
    fn from(group: ShortcutGroup) -> Self {
        Self::Shortcuts(group)
    }
}

impl From<ListBlock> for Block {
    fn from(list: ListBlock) -> Self {
        Self::List(list)
    }
}

impl From<ButtonSpec> for Block {
    fn from(button: ButtonSpec) -> Self {
        Self::Button(button)
    }
}

impl From<EmptyNotice> for Block {
    fn from(notice: EmptyNotice) -> Self {
        Self::Empty(notice)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::button_spec::Action;

    #[test]
    fn every_piece_converts_into_its_variant() {
        assert!(matches!(Block::from(Section::new("S")), Block::Section(_)));
        assert!(matches!(
            Block::from(Heading::new("H", "d")),
            Block::Heading(_)
        ));
    }

    #[test]
    fn lists_groups_and_buttons_convert_too() {
        assert!(matches!(
            Block::from(ShortcutGroup::new("G", "k")),
            Block::Shortcuts(_)
        ));
        assert!(matches!(
            Block::from(ListBlock::new("s", "none")),
            Block::List(_)
        ));
        assert!(matches!(
            Block::from(ButtonSpec::new("Go", Action::backend("go"))),
            Block::Button(_)
        ));
        assert!(matches!(
            Block::from(EmptyNotice::new("books", "None")),
            Block::Empty(_)
        ));
    }
}
