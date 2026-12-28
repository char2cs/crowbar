mod banner_block;
mod button_spec;
mod column;
mod heading;
mod list_block;
mod section;
mod webview_section;

pub use banner_block::BannerBlock;
pub use button_spec::{Action, ButtonSpec, Confirm};
pub use column::Column;
pub use heading::Heading;
pub use list_block::ListBlock;
pub use section::Section;
pub use webview_section::WebviewSection;

use crate::keys::ShortcutGroup;
use crate::schema::EmptyNotice;

#[derive(Debug, Clone, PartialEq)]
pub enum Block {
    Section(Section),
    Heading(Heading),
    Shortcuts(ShortcutGroup),
    List(ListBlock),
    Button(ButtonSpec),
    Empty(EmptyNotice),
    Webview(WebviewSection),
    Banner(BannerBlock),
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

impl From<WebviewSection> for Block {
    fn from(section: WebviewSection) -> Self {
        Self::Webview(section)
    }
}

impl From<BannerBlock> for Block {
    fn from(banner: BannerBlock) -> Self {
        Self::Banner(banner)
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
    use crate::schema::Action;

    fn kind(block: &Block) -> &'static str {
        match block {
            Block::Section(_) => "section",
            Block::Heading(_) => "heading",
            Block::Shortcuts(_) => "shortcuts",
            Block::List(_) => "list",
            Block::Button(_) => "button",
            Block::Empty(_) => "empty",
            Block::Webview(_) => "webview",
            Block::Banner(_) => "banner",
        }
    }

    #[test]
    fn every_piece_converts_into_its_variant() {
        let cases = [
            (Block::from(Section::new("S")), "section"),
            (Block::from(Heading::new("d")), "heading"),
            (Block::from(ShortcutGroup::new("G", "k")), "shortcuts"),
            (Block::from(ListBlock::new("s", "none")), "list"),
            (
                Block::from(ButtonSpec::new("Go", Action::backend("go"))),
                "button",
            ),
            (Block::from(EmptyNotice::new("books", "None")), "empty"),
            (Block::from(BannerBlock::new("safe")), "banner"),
            (
                Block::from(WebviewSection::new(
                    "dw",
                    "Workflows",
                    "ui/index.html#settings",
                )),
                "webview",
            ),
        ];
        for (block, expected) in cases {
            assert_eq!(kind(&block), expected);
        }
    }
}
