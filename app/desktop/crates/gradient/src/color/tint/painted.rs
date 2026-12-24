use crate::color::rgb::{CHANNELS, Rgb, Rgba, contrast_ratio};
use crate::gradient::fill;
use crate::paint::backdrop::{Conditions, SidebarSide, nominal_under};
use crate::theme::space_theme::SpaceTheme;

const WINDOW: [f64; 2] = [1440.0, 900.0];
const ROWS: u8 = 5;
const FIRST_TABS_PAST_SIDEBAR: [f64; 2] = [130.0, 260.0];
const TAB_ROW: f64 = 20.0;

#[derive(Debug)]
pub(crate) struct Painted {
    under_text: Vec<Rgb>,
    behind_sidebar: Rgb,
}

pub fn behind_sidebar(
    theme: &SpaceTheme,
    conditions: Conditions,
) -> Rgb {
    Painted::of(theme, conditions).behind_sidebar()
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
        let side = conditions.sidebar();
        let from_edge = |x: f64| match side {
            SidebarSide::Left => x,
            SidebarSide::Right => width - x,
        };
        let wide = f64::from(conditions.sidebar_width());
        let across = [0.0, wide / 2.0, wide];
        let sidebar: Vec<Rgb> = (0..=ROWS)
            .flat_map(|row| across.map(|x| shown([from_edge(x), down(row)])))
            .collect();
        let tabs = FIRST_TABS_PAST_SIDEBAR.map(|past| shown([from_edge(wide + past), TAB_ROW]));
        Self {
            behind_sidebar: mean(sidebar.iter().copied()),
            under_text: sidebar.into_iter().chain(tabs).collect(),
        }
    }

    pub(crate) fn behind_sidebar(&self) -> Rgb {
        self.behind_sidebar
    }

    pub(crate) fn worst(
        &self,
        text: Rgb,
    ) -> Rgb {
        let samples = self.under_text.iter().copied();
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
    use crate::paint::backdrop::{Backing, Scheme};
    use crate::test_support::theme;

    const CASES: [(Scheme, u8); 2] = [(Scheme::Light, 233), (Scheme::Dark, 19)];

    #[test]
    fn behind_the_sidebar_of_a_space_without_dots_is_the_blank_window() {
        for (scheme, shade) in CASES {
            let conditions = Conditions::new(scheme, Backing::Opaque);
            let found = behind_sidebar(&SpaceTheme::default(), conditions);
            assert_eq!(found, Rgb::new(shade, shade, shade), "{scheme:?}");
        }
    }

    #[test]
    fn the_samples_follow_the_text_out_as_the_sidebar_widens() {
        let conditions = Conditions::new(Scheme::Light, Backing::Opaque);
        let blend = theme(&[[255, 255, 0], [0, 0, 255]], 0.8);
        let behind = |under: Conditions| Painted::of(&blend, under).behind_sidebar();
        let default = behind(conditions);
        assert_eq!(default, behind(conditions.with_sidebar_width(260.0)));
        assert_ne!(default, behind(conditions.with_sidebar_width(640.0)));
    }

    #[test]
    fn a_blend_reads_worst_where_it_is_nearest_the_text() {
        let conditions = Conditions::new(Scheme::Light, Backing::Opaque);
        let painted = Painted::of(&theme(&[[255, 255, 0], [0, 0, 255]], 0.8), conditions);
        let [white, black] = [255, 0].map(|shade| painted.worst(Rgb::from([shade; 3])));
        let against = |color| contrast_ratio(Rgb::from([0; 3]), color);
        assert!(against(white) > against(black), "{white:?} {black:?}");
    }
}
