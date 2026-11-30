const BAND_GIVE: f32 = 0.15;
const BAND_MOST: f32 = 0.04;

pub(super) fn banded(k: f32) -> f32 {
    let within = k.clamp(0.0, 1.0);
    within + ((k - within) * BAND_GIVE).clamp(-BAND_MOST, BAND_MOST)
}

pub(super) fn unbanded(
    shown: f32,
    end: f32,
) -> f32 {
    let within = shown.clamp(0.0, end);
    within + (shown - within) / BAND_GIVE
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn past_an_end_only_a_part_shows_and_undoing_it_finds_the_travel() {
        let cases = [
            (-0.1, -0.015),
            (-1.0, -0.04),
            (0.0, 0.0),
            (0.5, 0.5),
            (1.1, 1.015),
            (9.0, 1.04),
        ];
        for (raw, shown) in cases {
            assert!((banded(raw) - shown).abs() < 1e-5, "{raw}");
        }
        let undone = [(-0.015, -0.1), (0.5, 0.5), (1.015, 1.1)];
        for (shown, raw) in undone {
            assert!((unbanded(shown, 1.0) - raw).abs() < 1e-5, "{shown}");
        }
    }
}
