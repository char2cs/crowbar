use crate::shell::dialogs::modal::pane_modal_event::PaneModalEvent;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Dismissal {
    Immediate,
    AsksPage,
    Asked,
}

impl Dismissal {
    pub(crate) fn ask(&mut self) -> PaneModalEvent {
        if *self == Self::Immediate {
            return PaneModalEvent::Close;
        }
        *self = Self::Asked;
        PaneModalEvent::AskDismiss
    }

    pub(super) fn was_asked(self) -> bool {
        self == Self::Asked
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_page_without_a_handler_is_closed_and_one_with_a_handler_is_asked_once_then_remembered() {
        let mut immediate = Dismissal::Immediate;
        assert_eq!(immediate.ask(), PaneModalEvent::Close);
        assert!(!immediate.was_asked());
        let mut asks = Dismissal::AsksPage;
        assert!(!asks.was_asked());
        assert_eq!(asks.ask(), PaneModalEvent::AskDismiss);
        assert!(asks.was_asked());
    }
}
