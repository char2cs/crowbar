use crate::color::color_dot::{DotKind, FIELD_SIZE, Point};
use crate::color::rgb::{CHANNELS, Rgb, byte};

const PADDING: f64 = 30.0;
const DOT_HALF: f64 = 29.0;
const SAMPLE_SIZE: f64 = FIELD_SIZE + PADDING * 2.0;
const SAMPLE_CENTRE: f64 = SAMPLE_SIZE / 2.0;
const SAMPLE_RADIUS: f64 = (SAMPLE_SIZE - PADDING) / 2.0;
const SAMPLE_BIAS: f64 = 0.2;
const FULL_TURN: f64 = 360.0;
const SECTOR_TURN: f64 = 60.0;
const FREE_SATURATION: f64 = 90.0;
const FREE_SATURATION_SPAN: f64 = 10.0;
const PERCENT: f64 = 100.0;
const BYTE_SCALE: f64 = 255.0;
const THIRD: f64 = 1.0 / 3.0;
const SIXTH: f64 = 1.0 / 6.0;
const HALF: f64 = 1.0 / 2.0;
const TWO_THIRDS: f64 = 2.0 / 3.0;
const HUE_SLOPE: f64 = 6.0;

pub fn dot_color(
    at: Point,
    kind: DotKind,
    lightness: u8,
) -> (Rgb, u8) {
    let dx = at.x() + DOT_HALF - SAMPLE_CENTRE;
    let dy = at.y() + DOT_HALF - SAMPLE_CENTRE;
    let distance = (dx * dx + dy * dy).sqrt() - SAMPLE_BIAS;
    let hue = dy.atan2(dx).to_degrees().rem_euclid(FULL_TURN);
    let closeness = 1.0 - (distance / SAMPLE_RADIUS).min(1.0);
    let spread = (1.0 - closeness) * PERCENT;
    let saturation = match kind {
        DotKind::ExplicitLightness => {
            let brightness = f64::from(lightness) / PERCENT;
            return (from_hsb(hue, closeness, brightness), lightness);
        },
        DotKind::Free => FREE_SATURATION + (1.0 - closeness) * FREE_SATURATION_SPAN,
        DotKind::ExplicitBlackWhite => 0.0,
    };
    let own = byte(spread);
    let lit = f64::from(own) / PERCENT;
    let color = from_hsl(hue / FULL_TURN, saturation / PERCENT, lit);
    (color, own)
}

fn from_hsl(
    hue: f64,
    saturation: f64,
    lightness: f64,
) -> Rgb {
    if lightness < HALF {
        return from_ramp(hue, lightness * (1.0 + saturation), lightness);
    }
    from_ramp(
        hue,
        lightness + saturation - lightness * saturation,
        lightness,
    )
}

fn from_ramp(
    hue: f64,
    upper: f64,
    lightness: f64,
) -> Rgb {
    let lower = 2.0 * lightness - upper;
    let channel = |turn: f64| ramp(lower, upper, turn) * BYTE_SCALE;
    Rgb::rounded([channel(hue + THIRD), channel(hue), channel(hue - THIRD)])
}

fn ramp(
    lower: f64,
    upper: f64,
    turn: f64,
) -> f64 {
    let turn = turn.rem_euclid(1.0);
    if turn < SIXTH {
        return lower + (upper - lower) * HUE_SLOPE * turn;
    }
    if turn < HALF {
        return upper;
    }
    if turn < TWO_THIRDS {
        return lower + (upper - lower) * (TWO_THIRDS - turn) * HUE_SLOPE;
    }
    lower
}

fn from_hsb(
    hue: f64,
    saturation: f64,
    brightness: f64,
) -> Rgb {
    let chroma = brightness * saturation;
    let second = chroma * (1.0 - (((hue / SECTOR_TURN) % 2.0) - 1.0).abs());
    let floor = brightness - chroma;
    let sectors: [[f64; CHANNELS]; _] = [
        [chroma, second, 0.0],
        [second, chroma, 0.0],
        [0.0, chroma, second],
        [0.0, second, chroma],
        [second, 0.0, chroma],
        [chroma, 0.0, second],
    ];
    let sector = byte((hue.rem_euclid(FULL_TURN) / SECTOR_TURN).floor());
    let picked = sectors.into_iter().cycle().nth(usize::from(sector));
    let parts = picked.unwrap_or([chroma; CHANNELS]);
    Rgb::rounded(parts.map(|part| (part + floor) * BYTE_SCALE))
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = ((f64, f64), DotKind, u8, [u8; 3], u8);

    const CASES: &[Case] = &[
        (
            (330.0, 248.0),
            DotKind::ExplicitLightness,
            95,
            [242, 234, 228],
            95,
        ),
        (
            (282.0, 127.0),
            DotKind::ExplicitLightness,
            95,
            [242, 155, 187],
            95,
        ),
        (
            (255.0, 75.0),
            DotKind::ExplicitLightness,
            65,
            [166, 114, 157],
            65,
        ),
        (
            (244.0, 165.0),
            DotKind::ExplicitLightness,
            95,
            [242, 94, 108],
            95,
        ),
        (
            (340.0, 340.0),
            DotKind::ExplicitLightness,
            80,
            [204, 204, 204],
            80,
        ),
        (
            (172.0, 172.0),
            DotKind::ExplicitLightness,
            100,
            [255, 0, 0],
            100,
        ),
        ((172.0, 172.0), DotKind::Free, 50, [0, 0, 0], 0),
        ((300.0, 172.0), DotKind::Free, 50, [253, 99, 99], 69),
        ((172.0, 20.0), DotKind::Free, 50, [209, 164, 254], 82),
        ((60.0, 230.0), DotKind::Free, 50, [94, 252, 180], 68),
        ((0.0, 0.0), DotKind::Free, 50, [255, 255, 255], 100),
        (
            (180.0, 180.0),
            DotKind::ExplicitBlackWhite,
            50,
            [15, 15, 15],
            6,
        ),
        (
            (270.0, 180.0),
            DotKind::ExplicitBlackWhite,
            50,
            [135, 135, 135],
            53,
        ),
    ];

    #[test]
    fn a_position_gives_the_colour_zen_gives() {
        for &((x, y), kind, lightness, rgb, new_lightness) in CASES {
            let (color, next) = dot_color(Point::new(x, y), kind, lightness);
            assert_eq!(
                (color.channels(), next),
                (rgb, new_lightness),
                "({x}, {y}) {kind:?} at {lightness}"
            );
        }
    }
}
