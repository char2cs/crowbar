use gpui::{Div, Hsla, ParentElement, Styled, div, linear_color_stop, linear_gradient};

use crate::look::{BASE, GRADIENT_ANGLE, ORANGE, ORANGE_STRENGTH, TEAL, color};

fn clear(hue: Hsla) -> Hsla {
    Hsla { a: 0.0, ..hue }
}

fn layer(
    from: Hsla,
    to: Hsla,
) -> Div {
    div().absolute().size_full().bg(linear_gradient(
        GRADIENT_ANGLE,
        linear_color_stop(from, 0.0),
        linear_color_stop(to, 1.0),
    ))
}

pub(crate) fn backdrop() -> Div {
    let teal = color(TEAL);
    let orange = Hsla {
        a: ORANGE_STRENGTH,
        ..color(ORANGE)
    };
    div()
        .size_full()
        .bg(color(BASE))
        .child(layer(teal, clear(teal)))
        .child(layer(clear(orange), orange))
}

#[cfg(test)]
mod tests {
    use gpui::Fill;

    use super::*;

    #[test]
    fn the_backdrop_starts_from_the_base_tone() {
        let mut shown = backdrop();
        let expected: Fill = color(BASE).into();
        assert_eq!(shown.style().background, Some(expected));
    }
}
