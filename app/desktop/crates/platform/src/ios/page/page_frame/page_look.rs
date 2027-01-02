use objc2::Message as _;
use objc2::rc::Retained;
use objc2_ui_kit::{
    UICornerConfiguration, UICornerRadius, UIScrollView,
    UIScrollViewContentInsetAdjustmentBehavior, UIView,
};

use crate::intent::page::card_side::CardSide;
use crate::intent::page::touches::Touches;
use crate::ios::page::page_frame::PageFrame;
use crate::macos::apple::first_in_tree;

const CORNERS: usize = 4;

impl PageFrame {
    pub fn darken(
        &self,
        amount: f32,
    ) {
        self.shade.setAlpha(f64::from(amount.clamp(0.0, 1.0)));
    }

    pub fn lie_under_a_card(
        &self,
        side: Option<CardSide>,
    ) {
        self.card.fall(side, self.seen.bounds().size.width);
    }

    pub fn set_touches(
        &self,
        touches: Touches,
    ) {
        self.seen
            .setUserInteractionEnabled(touches == Touches::Taken);
    }

    pub fn set_opacity(
        &self,
        opacity: f32,
    ) {
        self.seen.setAlpha(f64::from(opacity));
    }

    pub fn round(
        &self,
        corners: [f64; CORNERS],
    ) {
        let [top_left, top_right, bottom_right, bottom_left] =
            corners.map(UICornerRadius::fixedRadius);
        let shape = UICornerConfiguration::configurationWithTopLeftRadius_topRightRadius_bottomLeftRadius_bottomRightRadius(
            Some(&top_left),
            Some(&top_right),
            Some(&bottom_left),
            Some(&bottom_right),
        );
        self.seen.setCornerConfiguration(&shape);
    }

    pub fn take_keyboard(&self) {
        if let Some(web) = self.page.view().subviews().firstObject() {
            web.becomeFirstResponder();
        }
    }

    pub fn let_keyboard_go(&self) {
        self.page.view().endEditing(true);
    }

    pub fn leave_status_bar(&self) {
        if let Some(scroller) = scroller_in(self.page.view()) {
            scroller.setScrollsToTop(false);
        }
    }

    pub fn hold_page_still(&self) {
        let Some(scroller) = scroller_in(self.page.view()) else {
            return;
        };
        scroller
            .setContentInsetAdjustmentBehavior(UIScrollViewContentInsetAdjustmentBehavior::Never);
        scroller.setScrollEnabled(false);
    }
}

fn scroller_in(view: &UIView) -> Option<Retained<UIScrollView>> {
    let children = |view: &Retained<UIView>| view.subviews().to_vec();
    let scrolls = |view: &Retained<UIView>| view.downcast_ref::<UIScrollView>().is_some();
    let found = first_in_tree(view.retain(), &scrolls, &children)?;
    found.downcast().ok()
}

#[cfg(test)]
mod tests {
    use crate::intent::page::touches::Touches;
    use crate::ios::page::page_frame::PageFrame;
    use crate::ios::page::test_support::parentless;

    #[test]
    fn a_page_is_darkened_between_nothing_and_black() {
        let (parent, main_thread) = parentless();
        let frame = PageFrame::within(&parent, main_thread);
        for (asked, dark) in [(-1.0, 0.0), (0.5, 0.5), (2.0, 1.0)] {
            frame.darken(asked);
            assert!((frame.shade.alpha() - dark).abs() < f64::EPSILON, "{asked}");
        }
    }

    #[test]
    fn what_lies_over_a_page_gets_its_touches() {
        let (parent, main_thread) = parentless();
        let frame = PageFrame::within(&parent, main_thread);
        for (touches, takes) in [(Touches::LetThrough, false), (Touches::Taken, true)] {
            frame.set_touches(touches);
            assert_eq!(frame.seen.isUserInteractionEnabled(), takes, "{touches:?}");
        }
    }
}
