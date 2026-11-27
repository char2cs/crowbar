mod overlay;
mod paint;

use crate::backdrop::{Backing, Conditions, Fill, Scheme};
use crate::color_dot::ColorDot;
use crate::rgb::{CHANNELS, Rgb, Rgba, mix_oklab};
use crate::space_theme::{CustomColor, SpaceTheme};
use paint::Paint;

const BLANK_VEIL: f64 = 0.4;
const LIGHT_BLANK: f64 = 233.0;
const DARK_BLANK: f64 = 19.0;

pub fn fill(
    theme: &SpaceTheme,
    conditions: Conditions,
) -> Fill {
    let paint = Paint::of(conditions, theme.opacity());
    let dots = theme.field().dots().iter().copied().map(ColorDot::color);
    let dots: Vec<Rgb> = dots.collect();
    let field = dots.iter().map(|dot| paint.stop(dot.exact()));
    let custom = theme.custom().iter().map(CustomColor::color);
    let painted: Vec<Rgba> = field.chain(custom).collect();
    match (painted.as_slice(), dots.as_slice(), theme.custom()) {
        ([], ..) => Fill::Solid(blank(conditions)),
        (&[only], ..) => Fill::Solid(only),
        (_, &[first, second, ref rest @ ..], []) => {
            blend(paint, [first, second], rest.first().copied())
        },
        _ => Fill::Custom(painted),
    }
}

fn blend(
    paint: Paint,
    [first, second]: [Rgb; 2],
    third: Option<Rgb>,
) -> Fill {
    let overlay = third.map(|third| overlay::strips(paint, [first, second, third]));
    Fill::Blend {
        base: base(paint, first, second),
        overlay: overlay.unwrap_or_default(),
    }
}

fn blank(conditions: Conditions) -> Rgba {
    let (shade, alpha) = match (conditions.backing(), conditions.scheme()) {
        (Backing::Translucent, Scheme::Light) => (0.0, 0.0),
        (Backing::Translucent, Scheme::Dark) => (0.0, BLANK_VEIL),
        (Backing::Opaque, Scheme::Light) => (LIGHT_BLANK, 1.0),
        (Backing::Opaque, Scheme::Dark) => (DARK_BLANK, 1.0),
    };
    Rgba::new([shade; CHANNELS], alpha)
}

fn base(
    paint: Paint,
    first: Rgb,
    second: Rgb,
) -> Vec<Rgba> {
    let last = overlay::LAST_STOP;
    let positions = (0..=last).map(|stop| f64::from(stop) / f64::from(last));
    let mixed = positions.map(|at| mix_oklab(first, second, overlay::base_share(at)));
    mixed.map(|color| paint.stop(color)).collect()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{near, theme};

    type Painted = ([f64; 3], f64);
    type Single = ([u8; 3], [Painted; 4]);
    type Stops = (Conditions, f64, &'static [(usize, [f64; 3])], f64);

    const RED: [u8; 3] = [255, 0, 0];
    const BLUE: [u8; 3] = [0, 0, 255];
    const FOUR: [Conditions; 4] = [
        Conditions::new(Scheme::Light, Backing::Translucent),
        Conditions::new(Scheme::Light, Backing::Opaque),
        Conditions::new(Scheme::Dark, Backing::Translucent),
        Conditions::new(Scheme::Dark, Backing::Opaque),
    ];

    const SINGLE: &[Single] = &[
        (
            [242, 234, 228],
            [
                ([244.0, 237.0, 232.0], 0.454),
                ([251.0, 248.0, 246.0], 1.0),
                ([210.0, 203.0, 198.0], 0.454),
                ([95.0, 92.0, 90.0], 1.0),
            ],
        ),
        (
            [78, 58, 90],
            [
                ([104.0, 87.0, 114.0], 0.454),
                ([195.0, 188.0, 199.0], 1.0),
                ([69.0, 52.0, 80.0], 0.454),
                ([39.0, 32.0, 43.0], 1.0),
            ],
        ),
    ];

    const NONE: [Painted; 4] = [
        ([0.0, 0.0, 0.0], 0.0),
        ([233.0, 233.0, 233.0], 1.0),
        ([0.0, 0.0, 0.0], 0.4),
        ([19.0, 19.0, 19.0], 1.0),
    ];

    const BASES: &[Stops] = &[
        (
            FOUR[0],
            0.5,
            &[
                (0, [255.0, 37.0, 37.0]),
                (1, [231.0, 84.0, 100.0]),
                (4, [160.0, 108.0, 173.0]),
                (6, [111.0, 100.0, 213.0]),
                (9, [37.0, 37.0, 255.0]),
                (11, [37.0, 37.0, 255.0]),
            ],
            0.454,
        ),
        (
            FOUR[3],
            0.8,
            &[
                (0, [227.0, 2.0, 2.0]),
                (6, [78.0, 67.0, 183.0]),
                (11, [2.0, 2.0, 227.0]),
            ],
            1.0,
        ),
    ];

    fn assert_solid(
        found: &Fill,
        (channels, alpha): Painted,
        context: &str,
    ) {
        let Fill::Solid(color) = found else {
            panic!("{context}: {found:?}");
        };
        assert!(near(*color, channels, alpha), "{context}: {color:?}");
    }

    fn assert_dot(
        dot: [u8; 3],
        expected: [Painted; 4],
    ) {
        for (conditions, painted) in FOUR.into_iter().zip(expected) {
            let found = fill(&theme(&[dot], &[], 0.5), conditions);
            assert_solid(&found, painted, &format!("{dot:?} {conditions:?}"));
        }
    }

    fn blended(
        conditions: Conditions,
        opacity: f64,
    ) -> Vec<Rgba> {
        match fill(&theme(&[RED, BLUE], &[], opacity), conditions) {
            Fill::Blend { base, overlay } if overlay.is_empty() => base,
            other => panic!("a two colour blend: {other:?}"),
        }
    }

    #[test]
    fn one_colour_fills_the_window() {
        for &(dot, expected) in SINGLE {
            assert_dot(dot, expected);
        }
    }

    #[test]
    fn no_colour_leaves_the_window_blank() {
        for (conditions, painted) in FOUR.into_iter().zip(NONE) {
            let found = fill(&theme(&[], &[], 0.5), conditions);
            assert_solid(&found, painted, &format!("{conditions:?}"));
        }
    }

    #[test]
    fn two_colours_blend_in_twelve_stops() {
        for &(conditions, opacity, stops, alpha) in BASES {
            let base = blended(conditions, opacity);
            assert_eq!(base.len(), 12, "{conditions:?}");
            let off = stops
                .iter()
                .find(|&&(stop, channels)| !near(base[stop], channels, alpha));
            assert_eq!(off, None, "{conditions:?}: {base:?}");
        }
    }

    #[test]
    fn a_custom_colour_alone_is_painted_exactly_as_picked() {
        let found = fill(&theme(&[], &["#ff000080"], 0.5), FOUR[0]);
        assert_solid(&found, ([255.0, 0.0, 0.0], 128.0 / 255.0), "alone");
    }

    #[test]
    fn a_custom_colour_among_others_makes_even_stops_after_the_field() {
        let found = fill(&theme(&[RED], &["#0000ff80"], 0.5), FOUR[0]);
        let Fill::Custom(stops) = &found else {
            panic!("custom stops: {found:?}");
        };
        assert_eq!(stops.len(), 2, "{stops:?}");
        assert!(near(stops[0], [255.0, 37.0, 37.0], 0.454), "{stops:?}");
        assert!(
            near(stops[1], [0.0, 0.0, 255.0], 128.0 / 255.0),
            "{stops:?}"
        );
    }
}
