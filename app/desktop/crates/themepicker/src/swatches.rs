mod page_turn;
mod swatch_art;
mod swatch_row;

use std::sync::Arc;
use std::time::{Duration, Instant};

use gpui::RenderImage;
use gradient::pages;
use ui::{CubicBezier, Glide, Motion};

use crate::controls::ButtonState;
use page_turn::PageTurn;
use swatch_art::SwatchArt;

const SLIDE_SPAN: Duration = Duration::from_millis(300);

#[derive(Debug)]
pub(crate) struct Swatches {
    page: usize,
    slide: Glide,
    art: SwatchArt,
}

impl Default for Swatches {
    fn default() -> Self {
        Self {
            page: 0,
            slide: Glide::resting(0.0, SLIDE_SPAN, CubicBezier::EASE),
            art: SwatchArt::default(),
        }
    }
}

impl Swatches {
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
        let page = u16::try_from(self.page).unwrap_or(u16::MAX);
        self.slide.go_to(f32::from(page), now, motion);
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

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_row_starts_on_the_first_page() {
        let swatches = Swatches::default();
        assert_eq!(swatches.caret_state(PageTurn::Back), ButtonState::Disabled);
        assert_eq!(swatches.caret_state(PageTurn::Forward), ButtonState::Ready);
    }
}
