use objc2::rc::Retained;
use objc2_core_foundation::{CGFloat, CGPoint, CGRect, CGSize};
use objc2_ui_kit::{UIBezierPath, UIView, UIViewAutoresizing};

use crate::intent::page::card_side::CardSide;

const DARK: f32 = 0.18;
const BLUR: CGFloat = 20.0;
const HALF: CGFloat = 200.0;
const TALL: CGFloat = 6000.0;

#[derive(Debug)]
pub(in crate::ios::page) struct CardShadow(pub(super) Retained<UIView>);

impl CardShadow {
    pub(super) fn of(card: Retained<UIView>) -> Self {
        let around = CGPoint::new(-HALF, -TALL / 2.0);
        let around = CGRect::new(around, CGSize::new(2.0 * HALF, TALL));
        let layer = card.layer();
        layer.setShadowPath(Some(&UIBezierPath::bezierPathWithRect(around).CGPath()));
        layer.setShadowOpacity(DARK);
        layer.setShadowRadius(BLUR);
        layer.setShadowOffset(CGSize::ZERO);
        card.setUserInteractionEnabled(false);
        card.setHidden(true);
        Self(card)
    }

    pub(in crate::ios::page) fn fall(
        &self,
        side: Option<CardSide>,
        width: CGFloat,
    ) {
        self.0.setHidden(side.is_none());
        let (middle, clings) = match side {
            Some(CardSide::Right) => (width + HALF, UIViewAutoresizing::FlexibleLeftMargin),
            _ => (-HALF, UIViewAutoresizing::FlexibleRightMargin),
        };
        self.0.setAutoresizingMask(clings);
        let middle = CGPoint::new(middle, 0.0);
        self.0.setFrame(CGRect::new(middle, CGSize::ZERO));
    }
}

#[cfg(test)]
mod tests {
    use objc2::MainThreadOnly as _;

    use super::*;
    use crate::ios::page::test_support::parentless;

    #[test]
    fn the_shadow_falls_from_beside_the_page_and_only_under_a_card() {
        const CASES: [(Option<CardSide>, CGFloat); 3] = [
            (Some(CardSide::Right), 500.0),
            (Some(CardSide::Left), -200.0),
            (None, -200.0),
        ];
        let (_, main_thread) = parentless();
        let view = UIView::initWithFrame(UIView::alloc(main_thread), CGRect::ZERO);
        let card = CardShadow::of(view);
        for (side, want) in CASES {
            card.fall(side, 300.0);
            let at = card.0.frame().origin.x;
            assert!((at - want).abs() < CGFloat::EPSILON, "{side:?}: {at}");
            assert_eq!(card.0.isHidden(), side.is_none(), "{side:?}");
        }
    }
}
