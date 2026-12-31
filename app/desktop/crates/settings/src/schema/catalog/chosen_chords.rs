use std::collections::BTreeMap;

use crate::schema::catalog::client::keybindings::preset_overrides;
use crate::values::Value;

pub fn chosen_chords(
    own: Option<&Value>,
    preset: Option<&Value>,
) -> BTreeMap<String, String> {
    let preset = preset.and_then(Value::as_text).unwrap_or_default();
    let mut chosen = preset_overrides(preset);
    if let Some(Value::Map(overrides)) = own {
        chosen.extend(overrides.clone());
    }
    chosen
}

#[cfg(test)]
mod tests {
    use super::*;

    const REOPEN: &str = "tabs.reopenClosed";

    #[test]
    fn an_own_chord_wins_over_the_preset() {
        let own = Value::Map(BTreeMap::from([(REOPEN.to_owned(), "mod+y".to_owned())]));
        let compact = Value::from("compact");
        let cases = [
            (None, None, None),
            (None, Some(&compact), Some("mod+shift+r")),
            (Some(&own), Some(&compact), Some("mod+y")),
            (Some(&own), None, Some("mod+y")),
        ];
        for (own, preset, chord) in cases {
            let chosen = chosen_chords(own, preset);
            assert_eq!(chosen.get(REOPEN).map(String::as_str), chord, "{own:?}");
        }
    }
}
