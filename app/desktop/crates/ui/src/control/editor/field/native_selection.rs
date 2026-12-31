use gpui::{Hsla, rgba};

const WEBKIT_GTK_SELECTION: u32 = 0x3584_e44d;

pub(crate) fn native_selection() -> Hsla {
    rgba(WEBKIT_GTK_SELECTION).into()
}

#[cfg(test)]
mod tests {
    use gpui::Rgba;

    use super::*;

    const ROW: [f32; 3] = [43.0, 42.0, 40.0];
    const WEBKIT_GTK: [f32; 3] = [46.0, 69.0, 96.0];

    #[test]
    fn over_a_hovered_row_it_draws_the_blue_webkit_gtk_draws() {
        let fill = Rgba::from(native_selection());
        let ink = [fill.r, fill.g, fill.b].map(|channel| channel * 255.0);
        for ((row, ink), expected) in ROW.iter().zip(ink).zip(WEBKIT_GTK) {
            let blended = row + (ink - row) * fill.a;
            assert!((blended - expected).abs() <= 1.5, "{blended} vs {expected}");
        }
    }
}
