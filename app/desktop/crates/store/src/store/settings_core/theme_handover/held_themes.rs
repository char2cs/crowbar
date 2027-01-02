use std::collections::BTreeMap;

use settings::Value;

const SPACE_THEMES: &str = "spaceThemes";

pub(super) fn of(values: &BTreeMap<String, Value>) -> BTreeMap<String, String> {
    match values.get(SPACE_THEMES) {
        Some(Value::Map(themes)) => themes.clone(),
        _ => BTreeMap::new(),
    }
}

pub(super) fn forget(
    values: &mut BTreeMap<String, Value>,
    is_done: impl Fn(&str) -> bool,
) {
    let mut themes = of(values);
    themes.retain(|space, _| !is_done(space));
    if themes.is_empty() {
        values.remove(SPACE_THEMES);
        return;
    }
    values.insert(SPACE_THEMES.to_owned(), Value::Map(themes));
}

#[cfg(test)]
mod tests {
    use super::*;

    fn held(spaces: &[&str]) -> Value {
        let themes = spaces
            .iter()
            .map(|space| ((*space).to_owned(), "{}".into()));
        Value::Map(themes.collect())
    }

    #[test]
    fn what_is_done_goes_and_the_key_with_the_last_of_them() {
        let cases = [
            (held(&["a", "b"]), Some(held(&["b"]))),
            (held(&["a"]), None),
            (held(&[]), None),
            (Value::Text("a".into()), None),
        ];
        for (stored, left) in cases {
            let mut values = BTreeMap::from([(SPACE_THEMES.to_owned(), stored.clone())]);
            forget(&mut values, |space| space == "a");
            assert_eq!(values.remove(SPACE_THEMES), left, "{stored:?}");
        }
    }
}
