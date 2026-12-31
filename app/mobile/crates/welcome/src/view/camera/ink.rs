use sheet::Color;

const FOUND: [u8; 3] = [207, 224, 162];

pub(crate) fn ink(lock: f32) -> Color {
    let toward = |part: u8| {
        let part = f32::from(part) / f32::from(u8::MAX);
        lock.mul_add(part - 1.0, 1.0)
    };
    let [red, green, blue] = FOUND.map(toward);
    Color {
        red,
        green,
        blue,
        alpha: 1.0,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn it_turns_from_white_to_green_on_a_code() {
        const CASES: [(f32, [u8; 3]); 3] =
            [(0.0, [255, 255, 255]), (0.5, [231, 240, 209]), (1.0, FOUND)];
        for (lock, wanted) in CASES {
            let found = ink(lock);
            let parts = [found.red, found.green, found.blue].map(|part| part * 255.0);
            let is_close = |(part, wanted): (f32, u8)| (part - f32::from(wanted)).abs() < 1.0;
            assert!(
                parts.into_iter().zip(wanted).all(is_close),
                "{lock}: {found:?}"
            );
        }
    }
}
