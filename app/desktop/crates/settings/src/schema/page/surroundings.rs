use crate::schema::Need;
use crate::schema::TouchPlace;
use crate::schema::page::{CardSource, Page, TitleControl};

impl Page {
    #[must_use]
    pub(crate) fn needing(
        mut self,
        need: Need,
    ) -> Self {
        self.need = Some(need);
        self
    }

    #[must_use]
    pub(crate) fn on_touch(
        mut self,
        (rank, label): (u8, &'static str),
    ) -> Self {
        self.touch = Some(TouchPlace { rank, label });
        self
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
}

#[cfg(test)]
mod tests {
    use super::*;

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
}
