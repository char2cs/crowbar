use objc2_ui_kit::UIColor;

use crate::ios::page::uikit_parent::UikitParent;

pub fn lay_ground(
    parent: &UikitParent,
    (red, green, blue): (f32, f32, f32),
) {
    let (red, green, blue) = (red.into(), green.into(), blue.into());
    let color = UIColor::colorWithRed_green_blue_alpha(red, green, blue, 1.0);
    let view = parent.view();
    view.setBackgroundColor(Some(&color));
    if let Some(window) = view.window() {
        window.setBackgroundColor(Some(&color));
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::ios::page::test_support::parentless;

    #[test]
    fn a_view_that_has_drawn_nothing_yet_shows_its_ground() {
        let (parent, _) = parentless();
        assert!(parent.view().backgroundColor().is_none());
        lay_ground(&parent, (1.0, 0.5, 0.25));
        let wanted = UIColor::colorWithRed_green_blue_alpha(1.0, 0.5, 0.25, 1.0);
        assert_eq!(parent.view().backgroundColor(), Some(wanted));
    }
}
