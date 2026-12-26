use crate::color::rgb::{CHANNELS, Rgb, combine};

const BYTE_SCALE: f64 = 255.0;
const LUMINANCE_CUTOFF: f64 = 0.039_28;
const LINEAR_SLOPE: f64 = 12.92;
const GAMMA: f64 = 2.4;
const GAMMA_OFFSET: f64 = 0.055;
const GAMMA_SCALE: f64 = 1.055;
const LUMINANCE_WEIGHTS: [f64; CHANNELS] = [0.2126, 0.7152, 0.0722];
const FLARE: f64 = 0.05;
const TEXT_TINT: f64 = 0.12;
const BUBBLE_STEP: f64 = 0.92;
const READABLE_CONTRAST: f64 = 4.5;
const BLACK: Rgb = Rgb::new(0, 0, 0);
const WHITE: Rgb = Rgb::new(255, 255, 255);

pub fn contrast_ratio(
    a: Rgb,
    b: Rgb,
) -> f64 {
    let (first, second) = (luminance(a), luminance(b));
    (first.max(second) + FLARE) / (first.min(second) + FLARE)
}

pub fn titles(accent: Rgb) -> (Rgb, Rgb) {
    (
        blend(accent, BLACK, TEXT_TINT),
        blend(accent, WHITE, TEXT_TINT),
    )
}

pub fn readable_on_white(accent: Rgb) -> Rgb {
    std::iter::successors(Some(accent), |&color| {
        Some(blend(color, BLACK, BUBBLE_STEP))
    })
    .find(|&color| contrast_ratio(color, WHITE) >= READABLE_CONTRAST)
    .unwrap_or(BLACK)
}

pub(crate) fn blend(
    top: Rgb,
    bottom: Rgb,
    share: f64,
) -> Rgb {
    Rgb::rounded(combine(top.exact(), bottom.exact(), |over, under| {
        over * share + under * (1.0 - share)
    }))
}

fn luminance(color: Rgb) -> f64 {
    color
        .exact()
        .map(linear)
        .iter()
        .zip(LUMINANCE_WEIGHTS)
        .map(|(channel, weight)| channel * weight)
        .sum()
}

fn linear(channel: f64) -> f64 {
    let value = channel / BYTE_SCALE;
    if value <= LUMINANCE_CUTOFF {
        return value / LINEAR_SLOPE;
    }
    ((value + GAMMA_OFFSET) / GAMMA_SCALE).powf(GAMMA)
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = ([u8; 3], ([u8; 3], [u8; 3]), [u8; 3]);

    const CASES: &[Case] = &[
        (
            [242, 234, 228],
            ([29, 28, 27], [253, 252, 252]),
            [114, 111, 109],
        ),
        ([78, 58, 90], ([9, 7, 11], [234, 231, 235]), [78, 58, 90]),
        ([96, 108, 56], ([12, 13, 7], [236, 237, 231]), [96, 108, 56]),
        (
            [255, 133, 88],
            ([31, 16, 11], [255, 240, 235]),
            [168, 87, 58],
        ),
        (
            [128, 128, 128],
            ([15, 15, 15], [240, 240, 240]),
            [118, 118, 118],
        ),
    ];

    #[test]
    fn an_accent_gives_its_title_colours_and_a_readable_bubble() {
        for &(accent, (light, dark), bubble) in CASES {
            let accent = Rgb::from(accent);
            let (for_light, for_dark) = titles(accent);
            assert_eq!(
                (for_light.channels(), for_dark.channels()),
                (light, dark),
                "titles of {accent:?}"
            );
            assert_eq!(
                readable_on_white(accent).channels(),
                bubble,
                "bubble of {accent:?}"
            );
        }
    }

    type Pair = ([u8; 3], [u8; 3], f64);

    #[test]
    fn the_contrast_ratio_spans_one_to_twenty_one() {
        const CASES: &[Pair] = &[
            ([0, 0, 0], [255, 255, 255], 21.0),
            ([255, 255, 255], [0, 0, 0], 21.0),
            ([242, 234, 228], [242, 234, 228], 1.0),
            ([96, 108, 56], [255, 255, 255], 5.6765),
        ];
        for &(a, b, expected) in CASES {
            let ratio = contrast_ratio(Rgb::from(a), Rgb::from(b));
            assert!((ratio - expected).abs() < 0.001, "{a:?} {b:?}: {ratio}");
        }
    }
}
