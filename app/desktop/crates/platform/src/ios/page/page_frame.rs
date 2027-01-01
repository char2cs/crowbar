use block2::{RcBlock, StackBlock};
use objc2::rc::Retained;
use objc2::{MainThreadMarker, MainThreadOnly as _};
use objc2_core_foundation::CGRect;
use objc2_ui_kit::{UIColor, UIView, UIViewAutoresizing};
use raw_window_handle::{HandleError, HasWindowHandle, WindowHandle};

use crate::intent::keyboard::keyboard_motion::KeyboardMotion;
use crate::ios::page::keyboard_curve::options;
use crate::ios::page::page_place::PagePlace;
use crate::ios::page::uikit_parent::UikitParent;

#[derive(Debug)]
pub struct PageFrame {
    pub(super) seen: Retained<UIView>,
    pub(in crate::ios) page: UikitParent,
    pub(super) shade: Retained<UIView>,
}

impl PageFrame {
    #[must_use]
    pub fn within(
        parent: &UikitParent,
        main_thread: MainThreadMarker,
    ) -> Self {
        let bare = || UIView::initWithFrame(UIView::alloc(main_thread), CGRect::ZERO);
        let (seen, page, shade) = (bare(), bare(), bare());
        seen.setClipsToBounds(true);
        shade.setBackgroundColor(Some(&UIColor::blackColor()));
        shade.setAlpha(0.0);
        shade.setUserInteractionEnabled(false);
        shade.setAutoresizingMask(
            UIViewAutoresizing::FlexibleWidth | UIViewAutoresizing::FlexibleHeight,
        );
        seen.addSubview(&page);
        seen.addSubview(&shade);
        parent.view().addSubview(&seen);
        Self {
            seen,
            page: UikitParent::of(page),
            shade,
        }
    }

    pub fn place(
        &self,
        place: PagePlace,
    ) {
        let moves = StackBlock::new(|| self.move_to(place));
        UIView::performWithoutAnimation(&moves, self.seen.mtm());
    }

    pub fn place_with_keyboard(
        &self,
        place: PagePlace,
        motion: KeyboardMotion,
    ) {
        let (seen, page) = (self.seen.clone(), self.page.clone());
        let moves = RcBlock::new(move || put(&seen, page.view(), place));
        UIView::animateWithDuration_delay_options_animations_completion(
            motion.seconds,
            0.0,
            options(motion),
            &moves,
            None,
            self.seen.mtm(),
        );
    }

    fn move_to(
        &self,
        place: PagePlace,
    ) {
        put(&self.seen, self.page.view(), place);
    }

    pub fn show(&self) {
        self.seen.setHidden(false);
    }

    pub fn hide(&self) {
        self.seen.setHidden(true);
    }

    pub fn move_into(
        &self,
        parent: &UikitParent,
    ) {
        parent.view().addSubview(&self.seen);
    }
}

fn put(
    seen: &UIView,
    page: &UIView,
    place: PagePlace,
) {
    if seen.frame() != place.seen() {
        seen.setFrame(place.seen());
    }
    if page.frame() != place.page() {
        page.setFrame(place.page());
    }
}

impl Drop for PageFrame {
    fn drop(&mut self) {
        self.seen.removeFromSuperview();
    }
}

impl HasWindowHandle for PageFrame {
    fn window_handle(&self) -> Result<WindowHandle<'_>, HandleError> {
        self.page.window_handle()
    }
}

#[cfg(test)]
mod tests {
    use objc2_core_foundation::{CGPoint, CGSize};

    use super::*;
    use crate::ios::page::test_support::parentless;

    #[test]
    fn a_page_keeps_its_size_while_another_covers_part_of_it() {
        let (parent, main_thread) = parentless();
        let frame = PageFrame::within(&parent, main_thread);
        frame.place(PagePlace {
            seen: [0.0, 100.0, 300.0, 700.0],
            page: [-90.0, 0.0, 390.0, 700.0],
        });
        assert_eq!(frame.seen.frame().size, CGSize::new(300.0, 700.0));
        let page = frame.page.view().frame();
        assert_eq!(page.origin, CGPoint::new(-90.0, 0.0));
        assert_eq!(page.size, CGSize::new(390.0, 700.0));
        assert_eq!(frame.shade.frame().size, frame.seen.frame().size);
    }

    #[test]
    fn a_page_leaves_its_window_with_its_frame() {
        let (parent, main_thread) = parentless();
        let frame = PageFrame::within(&parent, main_thread);
        assert_eq!(parent.view().subviews().len(), 1);
        drop(frame);
        assert_eq!(parent.view().subviews().len(), 0);
    }
}
