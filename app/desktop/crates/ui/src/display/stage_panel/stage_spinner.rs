use gpui::{
    Div, ElementId, Hsla, InteractiveElement as _, ParentElement as _, Pixels, Styled as _, div,
};

use crate::display::Spinner;

pub(super) fn stage_spinner(
    id: &'static str,
    (size, ink): (Pixels, Hsla),
) -> Div {
    let spinner = Spinner::new((ElementId::from(id), "loading"))
        .size(size)
        .color(ink);
    div()
        .absolute()
        .inset_0()
        .flex()
        .items_center()
        .justify_center()
        .debug_selector(|| "stage-action-spinner".into())
        .child(spinner)
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, black, px, size};

    use super::*;
    use crate::testing::test_support::probe::open;

    #[gpui::test]
    fn the_spinner_covers_the_whole_of_its_action(cx: &mut TestAppContext) {
        let window = open(cx, |_, _| {
            let action = div().relative().w(px(120.0)).h(px(34.0));
            action.child(stage_spinner("go", (px(13.0), black())))
        });
        let spinner = window
            .debug_bounds("stage-action-spinner")
            .expect("spinner");
        assert_eq!(spinner.size, size(px(120.0), px(34.0)));
    }
}
