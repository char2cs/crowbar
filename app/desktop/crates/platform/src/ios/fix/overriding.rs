use objc2::ClassType as _;
use objc2::runtime::{AnyClass, AnyObject, Sel};
use objc2_ui_kit::UIView;

use crate::ios::page::uikit_parent::UikitParent;

pub(super) fn overriding(
    parent: &UikitParent,
    method: Sel,
) -> Option<&'static AnyClass> {
    let view: &AnyObject = parent.view();
    let class = view.class();
    let own = class.instance_method(method);
    (own != UIView::class().instance_method(method)).then_some(class)
}

#[cfg(test)]
mod tests {
    use objc2::sel;

    use super::*;
    use crate::ios::page::test_support::parentless;

    #[test]
    fn a_plain_view_overrides_nothing() {
        let (plain, _) = parentless();
        assert!(overriding(&plain, sel!(touchesBegan:withEvent:)).is_none());
    }
}
