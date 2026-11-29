use crate::backdrop::{Conditions, nominal_under};
use crate::gradient::fill;
use crate::rgb::{Rgb, Rgba, contrast_ratio};
use crate::space_theme::SpaceTheme;

const WINDOW: [f64; 2] = [1440.0, 900.0];
const COLUMNS: u8 = 8;
const ROWS: u8 = 5;

#[derive(Debug)]
pub(crate) struct Painted(Vec<Rgb>);

impl Painted {
    pub(crate) fn of(
        theme: &SpaceTheme,
        conditions: Conditions,
    ) -> Self {
        let fill = fill(theme, conditions);
        let under = Rgba::new(nominal_under(conditions.scheme()).exact(), 1.0);
        let texture = theme.texture();
        let lit = 1.0 - texture.opacity() * texture.kind().shade();
        let [width, height] = WINDOW;
        let places = (0..=ROWS).flat_map(|row| (0..=COLUMNS).map(move |column| (column, row)));
        let samples = places.map(|(column, row)| {
            let x = width * f64::from(column) / f64::from(COLUMNS);
            let y = height * f64::from(row) / f64::from(ROWS);
            let shown = fill.sample([x, y], WINDOW).over(under);
            Rgb::rounded(shown.channels().map(|channel| channel * lit))
        });
        Self(samples.collect())
    }

    pub(crate) fn worst(
        &self,
        text: Rgb,
    ) -> Rgb {
        let samples = self.0.iter().copied();
        let worst =
            samples.min_by(|&a, &b| contrast_ratio(text, a).total_cmp(&contrast_ratio(text, b)));
        worst.unwrap_or(text)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::backdrop::{Backing, Scheme};
    use crate::test_support::theme;

    #[test]
    fn a_blend_reads_worst_where_it_is_nearest_the_text() {
        let conditions = Conditions::new(Scheme::Light, Backing::Opaque);
        let painted = Painted::of(&theme(&[[255, 255, 0], [0, 0, 255]], 0.8), conditions);
        let [white, black] = [255, 0].map(|shade| painted.worst(Rgb::from([shade; 3])));
        let against = |color| contrast_ratio(Rgb::from([0; 3]), color);
        assert!(against(white) > against(black), "{white:?} {black:?}");
    }
}
