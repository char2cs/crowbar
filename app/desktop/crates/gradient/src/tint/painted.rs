use crate::backdrop::{Conditions, nominal_under};
use crate::gradient::fill;
use crate::rgb::{CHANNELS, Rgb, Rgba, contrast_ratio};
use crate::space_theme::SpaceTheme;

const WINDOW: [f64; 2] = [1440.0, 900.0];
const COLUMNS: u8 = 8;
const ROWS: u8 = 5;
const SIDEBAR: [f64; 3] = [0.0, 130.0, 260.0];

#[derive(Debug)]
pub(crate) struct Painted {
    window: Vec<Rgb>,
    behind_sidebar: Rgb,
}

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
        let shown = |at: [f64; 2]| {
            let seen = fill.sample(at, WINDOW).over(under);
            Rgb::rounded(seen.channels().map(|channel| channel * lit))
        };
        let down = |row: u8| height * f64::from(row) / f64::from(ROWS);
        let across = |column: u8| width * f64::from(column) / f64::from(COLUMNS);
        let window =
            (0..=ROWS).flat_map(|row| (0..=COLUMNS).map(move |column| [across(column), down(row)]));
        let sidebar = (0..=ROWS).flat_map(|row| SIDEBAR.map(|x| [x, down(row)]));
        Self {
            window: window.map(shown).collect(),
            behind_sidebar: mean(sidebar.map(shown)),
        }
    }

    pub(crate) fn behind_sidebar(&self) -> Rgb {
        self.behind_sidebar
    }

    pub(crate) fn worst(
        &self,
        text: Rgb,
    ) -> Rgb {
        let samples = self.window.iter().copied();
        let worst =
            samples.min_by(|&a, &b| contrast_ratio(text, a).total_cmp(&contrast_ratio(text, b)));
        worst.unwrap_or(text)
    }
}

fn mean(colors: impl Iterator<Item = Rgb>) -> Rgb {
    let (sum, count) = colors.fold(([0.0; CHANNELS], 0.0), |(sum, count), color| {
        let [r, g, b] = color.exact();
        ([sum[0] + r, sum[1] + g, sum[2] + b], count + 1.0)
    });
    Rgb::rounded(sum.map(|channel| channel / f64::max(count, 1.0)))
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
