use crate::color::color_dot::{DotKind, Point};
use crate::color::harmony::Harmony;
use crate::color::rgb::Rgb;
use crate::theme::preset::Preset;

const PER_PAGE: usize = 9;
const PAGE_COUNT: usize = 7;

const PAGES: [[Preset; PER_PAGE]; PAGE_COUNT] = [
    [
        float(Point::new(330.0, 248.0), 95, &[Rgb::new(242, 234, 228)]),
        float(Point::new(282.0, 127.0), 95, &[Rgb::new(242, 155, 187)]),
        float(Point::new(255.0, 75.0), 65, &[Rgb::new(166, 114, 157)]),
        float(Point::new(244.0, 165.0), 95, &[Rgb::new(242, 94, 107)]),
        float(Point::new(234.0, 190.0), 100, &[Rgb::new(255, 133, 88)]),
        float(Point::new(217.0, 220.0), 97, &[Rgb::new(248, 213, 88)]),
        float(Point::new(135.0, 191.0), 91, &[Rgb::new(52, 232, 149)]),
        float(Point::new(84.0, 145.0), 85, &[Rgb::new(108, 186, 217)]),
        float(Point::new(99.0, 54.0), 54, &[Rgb::new(102, 103, 137)]),
    ],
    [
        analogous(
            Point::new(330.0, 248.0),
            95,
            &[
                Rgb::new(242, 234, 228),
                Rgb::new(238, 242, 228),
                Rgb::new(242, 228, 234),
            ],
        ),
        analogous(
            Point::new(282.0, 127.0),
            95,
            &[
                Rgb::new(242, 155, 187),
                Rgb::new(242, 196, 155),
                Rgb::new(224, 155, 242),
            ],
        ),
        analogous(
            Point::new(255.0, 75.0),
            65,
            &[
                Rgb::new(166, 114, 157),
                Rgb::new(166, 114, 114),
                Rgb::new(132, 114, 166),
            ],
        ),
        analogous(
            Point::new(244.0, 165.0),
            95,
            &[
                Rgb::new(242, 94, 107),
                Rgb::new(242, 204, 94),
                Rgb::new(242, 94, 230),
            ],
        ),
        analogous(
            Point::new(234.0, 190.0),
            100,
            &[
                Rgb::new(255, 133, 88),
                Rgb::new(238, 255, 88),
                Rgb::new(255, 88, 182),
            ],
        ),
        analogous(
            Point::new(217.0, 220.0),
            97,
            &[
                Rgb::new(248, 213, 88),
                Rgb::new(150, 248, 88),
                Rgb::new(248, 88, 96),
            ],
        ),
        analogous(
            Point::new(135.0, 191.0),
            91,
            &[
                Rgb::new(52, 232, 149),
                Rgb::new(52, 165, 232),
                Rgb::new(105, 232, 52),
            ],
        ),
        analogous(
            Point::new(84.0, 145.0),
            85,
            &[
                Rgb::new(108, 186, 217),
                Rgb::new(121, 108, 217),
                Rgb::new(108, 217, 157),
            ],
        ),
        analogous(
            Point::new(99.0, 54.0),
            54,
            &[
                Rgb::new(102, 103, 137),
                Rgb::new(130, 102, 137),
                Rgb::new(102, 132, 137),
            ],
        ),
    ],
    [
        float(Point::new(349.0, 219.0), 100, &[Rgb::new(254, 251, 250)]),
        float(Point::new(323.0, 94.0), 100, &[Rgb::new(255, 233, 243)]),
        float(Point::new(274.0, 47.0), 95, &[Rgb::new(241, 209, 236)]),
        float(Point::new(319.0, 154.0), 100, &[Rgb::new(255, 203, 209)]),
        float(Point::new(319.0, 219.0), 100, &[Rgb::new(255, 224, 211)]),
        float(Point::new(288.0, 292.0), 100, &[Rgb::new(255, 249, 229)]),
        float(Point::new(38.0, 265.0), 99, &[Rgb::new(222, 253, 235)]),
        float(Point::new(17.0, 125.0), 99, &[Rgb::new(220, 243, 252)]),
        float(Point::new(88.0, 36.0), 90, &[Rgb::new(197, 198, 229)]),
    ],
    [
        analogous(
            Point::new(349.0, 219.0),
            100,
            &[
                Rgb::new(254, 251, 250),
                Rgb::new(254, 254, 250),
                Rgb::new(254, 250, 252),
            ],
        ),
        analogous(
            Point::new(323.0, 94.0),
            100,
            &[
                Rgb::new(255, 233, 243),
                Rgb::new(255, 241, 233),
                Rgb::new(249, 233, 255),
            ],
        ),
        analogous(
            Point::new(274.0, 47.0),
            95,
            &[
                Rgb::new(241, 209, 236),
                Rgb::new(241, 209, 209),
                Rgb::new(219, 209, 241),
            ],
        ),
        analogous(
            Point::new(319.0, 154.0),
            100,
            &[
                Rgb::new(255, 203, 209),
                Rgb::new(255, 240, 203),
                Rgb::new(255, 203, 252),
            ],
        ),
        analogous(
            Point::new(319.0, 219.0),
            100,
            &[
                Rgb::new(255, 224, 211),
                Rgb::new(249, 255, 211),
                Rgb::new(255, 211, 235),
            ],
        ),
        analogous(
            Point::new(288.0, 292.0),
            100,
            &[
                Rgb::new(255, 249, 229),
                Rgb::new(239, 255, 229),
                Rgb::new(255, 229, 231),
            ],
        ),
        analogous(
            Point::new(38.0, 265.0),
            99,
            &[
                Rgb::new(222, 253, 235),
                Rgb::new(222, 245, 253),
                Rgb::new(235, 253, 222),
            ],
        ),
        analogous(
            Point::new(17.0, 125.0),
            99,
            &[
                Rgb::new(220, 243, 252),
                Rgb::new(224, 220, 252),
                Rgb::new(220, 252, 234),
            ],
        ),
        analogous(
            Point::new(88.0, 36.0),
            90,
            &[
                Rgb::new(197, 198, 229),
                Rgb::new(223, 197, 229),
                Rgb::new(197, 225, 229),
            ],
        ),
    ],
    [
        float(Point::new(188.0, 53.0), 35, &[Rgb::new(78, 58, 90)]),
        float(Point::new(244.0, 111.0), 41, &[Rgb::new(105, 53, 88)]),
        float(Point::new(255.0, 170.0), 56, &[Rgb::new(143, 64, 66)]),
        float(Point::new(233.0, 199.0), 69, &[Rgb::new(177, 109, 64)]),
        float(Point::new(232.0, 226.0), 84, &[Rgb::new(215, 179, 93)]),
        float(Point::new(250.0, 299.0), 80, &[Rgb::new(205, 204, 164)]),
        float(Point::new(85.0, 275.0), 66, &[Rgb::new(122, 169, 130)]),
        float(Point::new(112.0, 197.0), 38, &[Rgb::new(34, 97, 73)]),
        float(Point::new(117.0, 136.0), 42, &[Rgb::new(38, 69, 107)]),
    ],
    [
        analogous(
            Point::new(188.0, 53.0),
            35,
            &[
                Rgb::new(78, 58, 90),
                Rgb::new(90, 58, 75),
                Rgb::new(58, 65, 90),
            ],
        ),
        analogous(
            Point::new(244.0, 111.0),
            41,
            &[
                Rgb::new(105, 53, 88),
                Rgb::new(105, 61, 53),
                Rgb::new(79, 53, 105),
            ],
        ),
        analogous(
            Point::new(255.0, 170.0),
            56,
            &[
                Rgb::new(143, 64, 66),
                Rgb::new(143, 128, 64),
                Rgb::new(143, 64, 132),
            ],
        ),
        analogous(
            Point::new(233.0, 199.0),
            69,
            &[
                Rgb::new(177, 109, 64),
                Rgb::new(151, 177, 64),
                Rgb::new(177, 64, 113),
            ],
        ),
        analogous(
            Point::new(232.0, 226.0),
            84,
            &[
                Rgb::new(215, 179, 93),
                Rgb::new(149, 215, 93),
                Rgb::new(215, 93, 109),
            ],
        ),
        analogous(
            Point::new(250.0, 299.0),
            80,
            &[
                Rgb::new(205, 204, 164),
                Rgb::new(172, 205, 164),
                Rgb::new(205, 170, 164),
            ],
        ),
        analogous(
            Point::new(85.0, 275.0),
            66,
            &[
                Rgb::new(122, 169, 130),
                Rgb::new(122, 169, 169),
                Rgb::new(153, 169, 122),
            ],
        ),
        analogous(
            Point::new(112.0, 197.0),
            38,
            &[
                Rgb::new(34, 97, 73),
                Rgb::new(34, 68, 97),
                Rgb::new(47, 97, 34),
            ],
        ),
        analogous(
            Point::new(117.0, 136.0),
            42,
            &[
                Rgb::new(38, 69, 107),
                Rgb::new(64, 38, 107),
                Rgb::new(38, 107, 87),
            ],
        ),
    ],
    [
        grey(Point::new(340.0, 180.0), &[Rgb::new(224, 224, 224)]),
        grey(Point::new(337.0, 180.0), &[Rgb::new(224, 224, 224)]),
        grey(Point::new(315.0, 180.0), &[Rgb::new(192, 192, 192)]),
        grey(Point::new(292.0, 180.0), &[Rgb::new(160, 160, 160)]),
        grey(Point::new(270.0, 180.0), &[Rgb::new(128, 128, 128)]),
        grey(Point::new(247.0, 180.0), &[Rgb::new(96, 96, 96)]),
        grey(Point::new(225.0, 180.0), &[Rgb::new(64, 64, 64)]),
        grey(Point::new(202.0, 180.0), &[Rgb::new(32, 32, 32)]),
        grey(Point::new(180.0, 180.0), &[Rgb::new(0, 0, 0)]),
    ],
];

pub fn pages() -> &'static [[Preset; PER_PAGE]; PAGE_COUNT] {
    &PAGES
}

const fn float(
    at: Point,
    lightness: u8,
    swatch: &'static [Rgb],
) -> Preset {
    Preset {
        at,
        kind: DotKind::ExplicitLightness,
        lightness: Some(lightness),
        harmony: Harmony::Floating,
        swatch,
    }
}

const fn analogous(
    at: Point,
    lightness: u8,
    swatch: &'static [Rgb],
) -> Preset {
    Preset {
        harmony: Harmony::Analogous,
        ..float(at, lightness, swatch)
    }
}

const fn grey(
    at: Point,
    swatch: &'static [Rgb],
) -> Preset {
    Preset {
        at,
        kind: DotKind::ExplicitBlackWhite,
        lightness: None,
        harmony: Harmony::Floating,
        swatch,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn stray(preset: &Preset) -> (DotKind, Harmony, usize, bool) {
        let lit = preset.lightness().is_some();
        (preset.kind(), preset.harmony(), preset.swatch().len(), lit)
    }

    #[test]
    fn the_pages_alternate_single_colours_and_triples_before_the_greys() {
        use DotKind::{ExplicitBlackWhite as Grey, ExplicitLightness as Lit};
        use Harmony::{Analogous, Floating};
        const SHAPES: [(DotKind, Harmony, usize, bool); PAGE_COUNT] = [
            (Lit, Floating, 1, true),
            (Lit, Analogous, 3, true),
            (Lit, Floating, 1, true),
            (Lit, Analogous, 3, true),
            (Lit, Floating, 1, true),
            (Lit, Analogous, 3, true),
            (Grey, Floating, 1, false),
        ];
        for (page, (presets, shape)) in pages().iter().zip(SHAPES).enumerate() {
            let odd = presets.iter().map(stray).find(|&found| found != shape);
            assert_eq!(odd, None, "page {page}");
        }
    }

    #[test]
    fn a_fractional_grey_position_keeps_its_whole_part() {
        assert_eq!(pages()[6][1].at(), Point::new(337.0, 180.0), "337.5");
    }
}
