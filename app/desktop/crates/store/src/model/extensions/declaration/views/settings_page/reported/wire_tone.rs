use settings::Tone;

pub(super) fn wire_tone(name: &str) -> Tone {
    match name {
        "positive" => Tone::Success,
        "warning" => Tone::Warning,
        "negative" => Tone::Error,
        _ => Tone::Neutral,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_tone_the_daemon_names_is_worn_and_the_quiet_ones_are_neutral() {
        let cases = [
            ("positive", Tone::Success),
            ("warning", Tone::Warning),
            ("negative", Tone::Error),
            ("neutral", Tone::Neutral),
            ("muted", Tone::Neutral),
            ("accent", Tone::Neutral),
            ("later", Tone::Neutral),
            ("", Tone::Neutral),
        ];
        for (name, tone) in cases {
            assert_eq!(wire_tone(name), tone, "{name}");
        }
    }
}
