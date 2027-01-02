mod card_shadow;
mod page_look;

use block2::{RcBlock, StackBlock};
use objc2::rc::Retained;
use objc2::{MainThreadMarker, MainThreadOnly as _};
use objc2_core_foundation::CGRect;
use objc2_ui_kit::{NSObjectUIAccessibility as _, UIColor, UIView, UIViewAutoresizing};
use raw_window_handle::{HandleError, HasWindowHandle, WindowHandle};

use crate::intent::keyboard::keyboard_motion::KeyboardMotion;
use crate::ios::page::keyboard_curve::options;
use crate::ios::page::page_frame::card_shadow::CardShadow;
use crate::ios::page::page_place::PagePlace;
use crate::ios::page::uikit_parent::UikitParent;

#[derive(Debug)]
pub struct PageFrame {
    pub(super) seen: Retained<UIView>,
    pub(in crate::ios) page: UikitParent,
    pub(super) shade: Retained<UIView>,
    pub(super) card: CardShadow,
    pub(in crate::ios) main_thread: MainThreadMarker,
}

impl PageFrame {
    #[must_use]
    pub fn within(
        parent: &UikitParent,
        main_thread: MainThreadMarker,
    ) -> Self {
        let bare = || UIView::initWithFrame(UIView::alloc(main_thread), CGRect::ZERO);
        let (seen, page, shade, card) = (bare(), bare(), bare(), bare());
        seen.setClipsToBounds(true);
        shade.setBackgroundColor(Some(&UIColor::blackColor()));
        shade.setAlpha(0.0);
        shade.setUserInteractionEnabled(false);
        shade.setAutoresizingMask(
            UIViewAutoresizing::FlexibleWidth | UIViewAutoresizing::FlexibleHeight,
        );
        seen.addSubview(&page);
        seen.addSubview(&card);
        seen.addSubview(&shade);
        lay(&seen, parent.view());
        Self {
            seen,
            page: UikitParent::of(page),
            shade,
            card: CardShadow::of(card),
            main_thread,
        }
    }

    pub fn place(
        &self,
        place: PagePlace,
    ) {
        let moves = StackBlock::new(|| self.move_to(place));
        UIView::performWithoutAnimation(&moves, self.main_thread);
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
            self.main_thread,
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
        lay(&self.seen, parent.view());
    }
}

fn lay(
    seen: &UIView,
    parent: &UIView,
) {
    let raised = |view: &Retained<UIView>| view.layer().zPosition() > 0.0;
    let Some(glass) = parent.subviews().iter().find(raised) else {
        return parent.addSubview(seen);
    };
    parent.insertSubview_belowSubview(seen, &glass);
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
    seen.setAccessibilityElementsHidden(is_aside(seen), seen.mtm());
}

fn is_aside(seen: &UIView) -> bool {
    let room = seen.superview().map(|parent| parent.bounds().size.width);
    room.is_some_and(|width| seen.frame().origin.x >= width)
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
    fn a_page_lies_over_other_pages_and_below_what_stands_on_glass() {
        const CASES: [(f64, [usize; 3]); 2] = [(1.0, [1, 0, 2]), (0.0, [2, 1, 0])];
        for (height, want) in CASES {
            let (parent, main_thread) = parentless();
            let (other, _) = parentless();
            other.view().layer().setZPosition(height);
            let first = PageFrame::within(&parent, main_thread);
            parent.view().addSubview(other.view());
            let second = PageFrame::within(&parent, main_thread);
            first.move_into(&parent);
            let views = [&*first.seen, &*second.seen, other.view()].map(std::ptr::from_ref);
            let found = parent.view().subviews().to_vec();
            let found: Vec<_> = found.iter().map(Retained::as_ptr).collect();
            assert_eq!(found, want.map(|at| views[at]), "{height}");
        }
    }

    #[test]
    fn a_page_that_stands_off_to_the_side_is_not_read_out() {
        const CASES: [(f64, bool); 2] = [(300.0, true), (0.0, false)];
        let (parent, main_thread) = parentless();
        parent.view().setFrame(CGRect::new(
            CGPoint::new(0.0, 0.0),
            CGSize::new(300.0, 700.0),
        ));
        let frame = PageFrame::within(&parent, main_thread);
        for (x, unread) in CASES {
            stand_at(&frame, x);
            assert_eq!(is_unread(&frame, main_thread), unread, "{x}");
        }
    }

    fn stand_at(
        frame: &PageFrame,
        x: f64,
    ) {
        frame.place(PagePlace {
            seen: [x, 100.0, 300.0, 600.0],
            page: [0.0, 0.0, 300.0, 600.0],
        });
    }

    fn is_unread(
        frame: &PageFrame,
        main_thread: MainThreadMarker,
    ) -> bool {
        frame.seen.accessibilityElementsHidden(main_thread)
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
