mod free;

use serde::{Deserialize, Serialize};

use crate::color_dot::{ColorDot, DotKind, Point};
use crate::dot_color::dot_color;
use crate::harmony::Harmony;
use crate::preset::Preset;

const MAX_DOTS: usize = 3;
const DEFAULT_LIGHTNESS: u8 = 50;

#[derive(Debug, Clone, PartialEq, Default, Serialize, Deserialize)]
#[serde(default)]
pub struct DotSet {
    dots: Vec<ColorDot>,
    kind: DotKind,
    lightness: Option<u8>,
    harmony: Harmony,
}

impl DotSet {
    pub fn dots(&self) -> &[ColorDot] {
        &self.dots
    }

    pub fn kind(&self) -> DotKind {
        self.kind
    }

    pub fn lightness(&self) -> u8 {
        self.lightness.unwrap_or(DEFAULT_LIGHTNESS)
    }

    pub fn harmony(&self) -> Harmony {
        self.harmony
    }

    pub fn place(
        &mut self,
        at: Point,
    ) {
        if self.dots.is_empty() {
            *self = Self::default();
        }
        if self.harmony == Harmony::Floating {
            self.harmony = Harmony::with_angles(self.dots.len().saturating_sub(1));
        }
        self.arrange(at.clamped());
    }

    pub fn add(&mut self) {
        let count = self.dots.len();
        if let Some(primary) = ColorDot::primary(&self.dots).filter(|_| count < MAX_DOTS) {
            self.widen(primary, Harmony::with_angles(count));
            self.arrange(primary);
        }
    }

    pub fn remove_last(&mut self) {
        self.dots.pop();
        if self.dots.is_empty() {
            *self = Self::default();
        }
        if self.harmony != Harmony::Free || self.dots.len() < 2 {
            self.harmony = Harmony::with_angles(self.dots.len().saturating_sub(1));
        }
        if let Some(primary) = ColorDot::primary(&self.dots) {
            self.arrange(primary);
        }
    }

    pub fn remove_primary(&mut self) {
        let shift = self.dots.len().min(1);
        self.dots.rotate_left(shift);
        self.remove_last();
    }

    pub fn cycle_harmony(&mut self) {
        let count = self.dots.len();
        if let Some(primary) = ColorDot::primary(&self.dots).filter(|_| count > 1) {
            self.harmony = self.harmony.next_among(count - 1);
            self.arrange(primary);
        }
    }

    pub fn apply(
        &mut self,
        preset: &Preset,
    ) {
        self.kind = preset.kind();
        self.harmony = preset.harmony();
        self.lightness = preset.lightness().or(self.lightness);
        self.dots.truncate(preset.swatch().len());
        self.arrange(preset.at());
        if let Some((primary, exact)) = self.dots.first_mut().zip(preset.exact()) {
            *primary = ColorDot::new(primary.at(), exact);
        }
    }

    #[must_use]
    pub(crate) fn sanitized(mut self) -> Self {
        self.dots.truncate(MAX_DOTS);
        self
    }

    fn arrange(
        &mut self,
        primary: Point,
    ) {
        let mut places = self.harmony.positions(primary);
        places.extend(
            self.dots
                .iter()
                .skip(places.len())
                .copied()
                .map(ColorDot::at),
        );
        let (kind, mut lightness) = (self.kind, self.lightness());
        let recoloured = places.into_iter().map(|at| {
            let (color, own) = dot_color(at, kind, lightness);
            lightness = own;
            ColorDot::new(at, color)
        });
        self.dots = recoloured.collect();
        self.lightness = Some(lightness);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::preset::pages;

    type Shown = &'static [((f64, f64), [u8; 3])];
    type Act = fn(&mut DotSet);
    type Step = (Act, Harmony, u8, Shown);
    type Half = ((f64, f64), usize, [u8; 3]);
    type Moved = (Act, Harmony, Shown);
    type Applied = (
        (usize, usize),
        usize,
        (DotKind, Harmony, u8),
        &'static [[u8; 3]],
    );

    const RIGHT: (f64, f64) = (300.0, 171.0);
    const RED: [u8; 3] = [253, 99, 101];
    const PAIR: Shown = &[(RIGHT, RED), ((42.0, 171.0), [104, 252, 253])];
    const SPLIT: Shown = &[
        (RIGHT, RED),
        ((59.283, 235.5), [99, 253, 177]),
        ((59.283, 106.5), [104, 178, 253]),
    ];
    const ALONE: Shown = &[(RIGHT, RED)];
    const ANALOGOUS: Shown = &[
        (RIGHT, RED),
        ((253.92, 269.82), [252, 226, 94]),
        ((253.92, 72.18), [253, 99, 229]),
    ];
    const TRIADIC: Shown = &[
        (RIGHT, RED),
        ((106.5, 282.717), [99, 253, 101]),
        ((106.5, 59.283), [104, 105, 253]),
    ];

    const STEPS: &[Step] = &[
        (place_right, Harmony::Floating, 69, ALONE),
        (DotSet::add, Harmony::Complementary, 70, PAIR),
        (DotSet::add, Harmony::SplitComplementary, 70, SPLIT),
        (DotSet::add, Harmony::SplitComplementary, 70, SPLIT),
        (DotSet::cycle_harmony, Harmony::Analogous, 69, ANALOGOUS),
        (DotSet::cycle_harmony, Harmony::Triadic, 70, TRIADIC),
        (DotSet::cycle_harmony, Harmony::Free, 70, TRIADIC),
        (
            DotSet::cycle_harmony,
            Harmony::SplitComplementary,
            70,
            SPLIT,
        ),
        (DotSet::remove_last, Harmony::Complementary, 70, PAIR),
        (DotSet::remove_last, Harmony::Floating, 69, ALONE),
        (DotSet::cycle_harmony, Harmony::Floating, 69, ALONE),
        (DotSet::remove_last, Harmony::Floating, 50, &[]),
        (DotSet::add, Harmony::Floating, 50, &[]),
        (DotSet::remove_primary, Harmony::Floating, 50, &[]),
    ];

    const FROM_TRIADIC: &[Moved] = &[
        (
            DotSet::remove_primary,
            Harmony::Complementary,
            &[
                ((106.5, 282.717), [99, 253, 101]),
                ((235.5, 59.283), [251, 99, 253]),
            ],
        ),
        (
            |set| {
                set.remove_primary();
                set.place(Point::new(100.0, 100.0));
            },
            Harmony::Complementary,
            &[
                ((100.0, 100.0), [31, 85, 250]),
                ((242.0, 242.0), [249, 192, 21]),
            ],
        ),
        (
            |set| set.place(Point::new(600.0, 171.0)),
            Harmony::Triadic,
            &[
                ((342.0, 171.0), [255, 209, 210]),
                ((85.5, 319.090), [214, 255, 215]),
                ((85.5, 22.910), [219, 220, 255]),
            ],
        ),
        (
            |set| {
                set.remove_last();
                set.cycle_harmony();
            },
            Harmony::SingleAnalogous,
            &[(RIGHT, RED), ((253.92, 72.18), [253, 99, 229])],
        ),
    ];

    const THREE: &[[u8; 3]] = &[[242, 234, 228], [237, 242, 221], [242, 222, 230]];
    const LIT: DotKind = DotKind::ExplicitLightness;
    const GREY: DotKind = DotKind::ExplicitBlackWhite;
    const APPLIED: &[Applied] = &[
        ((1, 0), 0, (LIT, Harmony::Analogous, 95), THREE),
        ((1, 0), 3, (LIT, Harmony::Analogous, 95), THREE),
        ((6, 0), 0, (GREY, Harmony::Floating, 90), &[[230, 230, 230]]),
        ((6, 4), 3, (GREY, Harmony::Floating, 53), &[[135, 135, 135]]),
        ((0, 0), 3, (LIT, Harmony::Floating, 95), &[[242, 234, 228]]),
        ((0, 3), 0, (LIT, Harmony::Floating, 95), &[[242, 94, 107]]),
    ];

    fn place_right(set: &mut DotSet) {
        set.place(Point::new(RIGHT.0, RIGHT.1));
    }

    fn filled(count: usize) -> DotSet {
        let mut set = DotSet::default();
        if count > 0 {
            place_right(&mut set);
        }
        (1..count).for_each(|_| set.add());
        set
    }

    fn assert_shows(
        set: &DotSet,
        shown: Shown,
        context: &str,
    ) {
        assert_eq!(set.dots().len(), shown.len(), "{context}: {set:?}");
        let off = set.dots().iter().zip(shown).find(|&(dot, &((x, y), rgb))| {
            let far = (dot.at().x() - x).abs() > 0.01 || (dot.at().y() - y).abs() > 0.01;
            far || dot.color().channels() != rgb
        });
        assert_eq!(off, None, "{context}");
    }

    #[test]
    fn editing_follows_zen_step_by_step() {
        let mut set = DotSet::default();
        for (step, &(act, harmony, lightness, shown)) in STEPS.iter().enumerate() {
            act(&mut set);
            let context = format!("step {step}");
            let state = (set.kind(), set.harmony(), set.lightness());
            assert_eq!(state, (DotKind::Free, harmony, lightness), "{context}");
            assert_shows(&set, shown, &context);
        }
    }

    #[test]
    fn the_primary_moves_and_leaves_with_its_harmony() {
        for (row, &(act, harmony, shown)) in FROM_TRIADIC.iter().enumerate() {
            let mut set = filled(3);
            set.cycle_harmony();
            set.cycle_harmony();
            act(&mut set);
            assert_eq!(set.harmony(), harmony, "row {row}");
            assert_shows(&set, shown, &format!("row {row}"));
        }
    }

    #[test]
    fn a_preset_replaces_the_dots_with_its_own() {
        for &((page, index), before, expected, colors) in APPLIED {
            let mut set = filled(before);
            set.apply(&pages()[page][index]);
            let shown: Vec<[u8; 3]> = set
                .dots()
                .iter()
                .map(|dot| dot.color().channels())
                .collect();
            let state = (set.kind(), set.harmony(), set.lightness());
            assert_eq!(
                (state, shown.as_slice()),
                (expected, colors),
                "[{page}][{index}] over {before}"
            );
        }
    }

    #[test]
    fn a_channel_on_a_half_rounds_as_zens_does() {
        const CASES: &[Half] = &[
            ((200.0, 60.0), 2, [143, 151, 230]),
            ((342.0, 130.0), 0, [230, 210, 214]),
        ];
        for &((x, y), dot, rgb) in CASES {
            let mut set = DotSet::default();
            set.apply(&pages()[3][8]);
            set.place(Point::new(x, y));
            assert_eq!(set.dots()[dot].color().channels(), rgb, "({x}, {y})");
        }
    }

    #[test]
    fn edits_after_a_preset_keep_its_kind_and_lightness() {
        let mut set = DotSet::default();
        set.apply(&pages()[1][0]);
        set.remove_last();
        assert_shows(
            &set,
            &[
                ((330.0, 248.0), [242, 234, 228]),
                ((17.097, 96.468), [224, 234, 242]),
            ],
            "removed",
        );
        set.add();
        set.place(Point::new(200.0, 100.0));
        assert_shows(
            &set,
            &[
                ((200.0, 100.0), [222, 100, 242]),
                ((181.385, 246.988), [187, 242, 98]),
                ((110.385, 217.988), [100, 242, 155]),
            ],
            "moved",
        );
        assert_eq!(
            (set.kind(), set.lightness()),
            (DotKind::ExplicitLightness, 95),
            "kept"
        );
    }

    #[test]
    fn a_dot_added_to_a_grey_is_grey_too() {
        let mut set = DotSet::default();
        set.apply(&pages()[6][0]);
        set.add();
        assert_shows(
            &set,
            &[
                ((340.0, 180.0), [230, 230, 230]),
                ((2.0, 162.0), [232, 232, 232]),
            ],
            "added",
        );
        assert_eq!(
            (set.kind(), set.lightness()),
            (DotKind::ExplicitBlackWhite, 91),
            "grey"
        );
    }

    #[test]
    fn moving_stored_dots_without_a_harmony_gives_them_one() {
        let dot = r#"{"at":{"x":1.0,"y":2.0},"color":[1,2,3]}"#;
        let stored = format!(r#"{{"dots":[{dot},{dot}]}}"#);
        let mut set: DotSet = serde_json::from_str(&stored).expect("read");
        set.place(Point::new(300.0, 171.0));
        assert_eq!(set.harmony(), Harmony::Complementary, "{set:?}");
        assert_shows(&set, PAIR, "moved");
    }
}
