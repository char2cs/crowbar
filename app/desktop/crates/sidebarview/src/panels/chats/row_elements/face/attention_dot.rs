use gpui::{Div, InteractiveElement, Styled, div, px};
use sidebar::Attention;
use ui::{Palette, radius};

const DOT_SIZE: f32 = 6.0;

pub(crate) fn attention_dot(
    worst: Attention,
    palette: &Palette,
) -> Option<Div> {
    let (selector, fill) = match worst {
        Attention::Quiet => return None,
        Attention::Waiting => ("attention-waiting", palette.warning()),
        Attention::Failed => ("attention-failed", palette.destructive()),
    };
    let dot = div().debug_selector(move || selector.into()).flex_none();
    Some(dot.size(px(DOT_SIZE)).rounded(radius::FULL).bg(fill))
}

#[cfg(test)]
mod tests {
    use ui::{Surface, Theme};

    use super::*;

    #[test]
    fn only_something_wrong_draws_a_dot() {
        let palette = Theme::default().palette(Surface::Chrome);
        let cases = [
            (Attention::Quiet, false),
            (Attention::Waiting, true),
            (Attention::Failed, true),
        ];
        for (worst, drawn) in cases {
            assert_eq!(attention_dot(worst, &palette).is_some(), drawn, "{worst:?}");
        }
    }
}
