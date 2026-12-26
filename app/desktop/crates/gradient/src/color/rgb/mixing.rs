use crate::color::rgb::{CHANNELS, Rgb, combine};

const BYTE_SCALE: f64 = 255.0;
const LINEAR_CUTOFF: f64 = 0.040_45;
const GAMMA_CUTOFF: f64 = 0.003_130_8;
const LINEAR_SLOPE: f64 = 12.92;
const GAMMA: f64 = 2.4;
const GAMMA_OFFSET: f64 = 0.055;
const GAMMA_SCALE: f64 = 1.055;
const CUBE: i32 = 3;

const LMS_FROM_LINEAR: [[f64; CHANNELS]; CHANNELS] = [
    [0.412_221_470_8, 0.536_332_536_3, 0.051_445_992_9],
    [0.211_903_498_2, 0.680_699_545_1, 0.107_396_956_6],
    [0.088_302_461_9, 0.281_718_837_6, 0.629_978_700_5],
];
const OKLAB_FROM_LMS: [[f64; CHANNELS]; CHANNELS] = [
    [0.210_454_255_3, 0.793_617_785, -0.004_072_046_8],
    [1.977_998_495_1, -2.428_592_205, 0.450_593_709_9],
    [0.025_904_037_1, 0.782_771_766_2, -0.808_675_766],
];
const LMS_FROM_OKLAB: [[f64; CHANNELS]; CHANNELS] = [
    [1.0, 0.396_337_777_4, 0.215_803_757_3],
    [1.0, -0.105_561_345_8, -0.063_854_172_8],
    [1.0, -0.089_484_177_5, -1.291_485_548],
];
const LINEAR_FROM_LMS: [[f64; CHANNELS]; CHANNELS] = [
    [4.076_741_662_1, -3.307_711_591_3, 0.230_969_929_2],
    [-1.268_438_004_6, 2.609_757_401_1, -0.341_319_396_5],
    [-0.004_196_086_3, -0.703_418_614_7, 1.707_614_701],
];

pub fn mix_oklab(
    from: Rgb,
    to: Rgb,
    share: f64,
) -> [f64; CHANNELS] {
    let mixed = lerp(oklab(from.exact()), oklab(to.exact()), share);
    let cones = transform(&LMS_FROM_OKLAB, mixed).map(|root| root.powi(CUBE));
    transform(&LINEAR_FROM_LMS, cones).map(encode)
}

pub fn mix_linear(
    from: Rgb,
    to: Rgb,
    share: f64,
) -> [f64; CHANNELS] {
    mix_linear_exact(from.exact(), to.exact(), share)
}

pub(crate) fn mix_linear_exact(
    from: [f64; CHANNELS],
    to: [f64; CHANNELS],
    share: f64,
) -> [f64; CHANNELS] {
    lerp(from.map(decode), to.map(decode), share).map(encode)
}

fn lerp(
    from: [f64; CHANNELS],
    to: [f64; CHANNELS],
    share: f64,
) -> [f64; CHANNELS] {
    combine(from, to, |start, end| start + (end - start) * share)
}

fn transform(
    matrix: &[[f64; CHANNELS]; CHANNELS],
    vector: [f64; CHANNELS],
) -> [f64; CHANNELS] {
    let [x, y, z] = vector;
    matrix.map(|[a, b, c]| a * x + b * y + c * z)
}

fn oklab(color: [f64; CHANNELS]) -> [f64; CHANNELS] {
    let cones = transform(&LMS_FROM_LINEAR, color.map(decode)).map(f64::cbrt);
    transform(&OKLAB_FROM_LMS, cones)
}

fn decode(channel: f64) -> f64 {
    let value = channel / BYTE_SCALE;
    let size = value.abs();
    if size <= LINEAR_CUTOFF {
        return value / LINEAR_SLOPE;
    }
    ((size + GAMMA_OFFSET) / GAMMA_SCALE)
        .powf(GAMMA)
        .copysign(value)
}

fn encode(value: f64) -> f64 {
    let size = value.abs();
    if size <= GAMMA_CUTOFF {
        return (value * LINEAR_SLOPE * BYTE_SCALE).clamp(0.0, BYTE_SCALE);
    }
    let curved = GAMMA_SCALE * size.powf(1.0 / GAMMA) - GAMMA_OFFSET;
    (curved.copysign(value) * BYTE_SCALE).clamp(0.0, BYTE_SCALE)
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (
        fn(Rgb, Rgb, f64) -> [f64; 3],
        [u8; 3],
        [u8; 3],
        f64,
        [f64; 3],
    );

    const RED: [u8; 3] = [255, 0, 0];
    const GREEN: [u8; 3] = [0, 255, 0];
    const BLUE: [u8; 3] = [0, 0, 255];

    const CASES: &[Case] = &[
        (mix_oklab, RED, BLUE, 0.5, [140.362, 83.033, 162.308]),
        (mix_oklab, RED, BLUE, 0.25, [197.884, 73.02, 108.952]),
        (
            mix_oklab,
            [242, 234, 228],
            [237, 242, 221],
            0.5,
            [239.541, 238.021, 224.536],
        ),
        (mix_oklab, RED, BLUE, 0.0, [255.0, 0.0, 0.0]),
        (mix_oklab, RED, BLUE, 1.0, [0.0, 0.0, 255.0]),
        (mix_linear, RED, GREEN, 0.45, [195.681, 178.86, 0.0]),
        (mix_linear, RED, BLUE, 0.5, [187.516, 0.0, 187.516]),
    ];

    #[test]
    fn colours_mix_as_zen_mixes_them() {
        for (row, &(mix, from, to, share, expected)) in CASES.iter().enumerate() {
            let mixed = mix(Rgb::from(from), Rgb::from(to), share);
            let near = mixed
                .iter()
                .zip(expected)
                .all(|(a, b)| (a - b).abs() < 0.01);
            assert!(near, "row {row}: {mixed:?}, not {expected:?}");
        }
    }
}
