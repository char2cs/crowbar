mod page_turn;
mod swatch_art;
mod swatch_row;

use std::sync::Arc;
use std::time::{Duration, Instant};

use gpui::RenderImage;
use gradient::pages;
use ui::{CubicBezier, Glide, Motion};

use crate::knob::knob_button::ButtonState;
use page_turn::PageTurn;
use swatch_art::SwatchArt;

const SLIDE_SPAN: Duration = Duration::from_millis(300);

#[derive(Debug)]
pub(crate) struct Swatches {
    page: usize,
    slide: Glide,
    art: SwatchArt,
}

impl Swatches {
    pub(crate) fn on_page(page: usize) -> Self {
        let page = page.min(pages().len().saturating_sub(1));
        Self {
            page,
            slide: Glide::resting(offset(page), SLIDE_SPAN, CubicBezier::EASE),
            art: SwatchArt::default(),
        }
    }

    pub(crate) fn page(&self) -> usize {
        self.page
    }

    pub(crate) fn is_running(
        &self,
        (now, motion): (Instant, Motion),
    ) -> bool {
        self.slide.is_running(now, motion)
    }

    pub(crate) fn drawn(&self) -> impl Iterator<Item = Arc<RenderImage>> {
        self.art.drawn()
    }

    fn turn(
        &mut self,
        turn: PageTurn,
        (now, motion): (Instant, Motion),
    ) {
        self.page = turn.land(self.page, pages().len());
        self.slide.go_to(offset(self.page), now, motion);
    }

    fn caret_state(
        &self,
        turn: PageTurn,
    ) -> ButtonState {
        if turn.land(self.page, pages().len()) == self.page {
            return ButtonState::Disabled;
        }
        ButtonState::Ready
    }
}

fn offset(page: usize) -> f32 {
    f32::from(u16::try_from(page).unwrap_or(u16::MAX))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_row_starts_on_the_first_page() {
        let swatches = Swatches::on_page(0);
        assert_eq!(swatches.caret_state(PageTurn::Back), ButtonState::Disabled);
        assert_eq!(swatches.caret_state(PageTurn::Forward), ButtonState::Ready);
    }
}
