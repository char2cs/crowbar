const HUNDREDTHS: f64 = 100.0;

pub(super) fn opacity_of(text: &str) -> f64 {
    let number: f64 = text.trim().parse().unwrap_or(f64::NAN);
    if number.is_finite() {
        return number;
    }
    0.0
}

pub(super) fn stepped(
    text: &str,
    steps: f64,
) -> String {
    let hundredths = (opacity_of(text) * HUNDREDTHS).round() + steps;
    (hundredths.clamp(0.0, HUNDREDTHS) / HUNDREDTHS).to_string()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_opacity_steps_by_a_hundredth_between_0_and_1() {
        const CASES: &[(&str, f64, &str)] = &[
            ("1", -1.0, "0.99"),
            ("1", 1.0, "1"),
            ("0", -1.0, "0"),
            ("0.07", 1.0, "0.08"),
            ("", 1.0, "0.01"),
            ("5", -1.0, "1"),
        ];
        for &(text, steps, next) in CASES {
            assert_eq!(stepped(text, steps), next, "{text} {steps}");
        }
        assert!(opacity_of("inf") <= 0.0, "not a number");
    }
}
