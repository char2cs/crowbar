use serde::Serialize;
use serde::de::DeserializeOwned;
use serde_json::{Value, json};

const FILE: &str = include_str!("../../../ios/Tests/Contract/sheet.json");
const KIND: &str = "kind";
const UNHEARD: &str = "unheard";

fn listed(name: &str) -> Vec<Value> {
    let file: Value = serde_json::from_str(FILE).unwrap();
    file[name].as_array().unwrap().clone()
}

fn kind_of(example: &Value) -> String {
    let kind = example.get(KIND).unwrap_or(example);
    kind.as_str().unwrap().to_owned()
}

fn kinds_known_to<Type: DeserializeOwned>(example: &Value) -> Vec<String> {
    let unheard = match example {
        Value::Object(_) => json!({ KIND: UNHEARD }),
        _ => json!(UNHEARD),
    };
    let refusal = serde_json::from_value::<Type>(unheard).err().unwrap();
    let quoted = refusal.to_string();
    let names = quoted.split('`').skip(1).step_by(2);
    names.skip(1).map(str::to_owned).collect()
}

fn read_and_written_again<Type: Serialize + DeserializeOwned>(example: &Value) -> Value {
    let read: Type = serde_json::from_value(example.clone()).unwrap();
    let json = serde_json::to_string(&read).unwrap();
    serde_json::from_str(&json).unwrap()
}

fn is_full(value: &Value) -> bool {
    match value {
        Value::Null => false,
        Value::String(text) => !text.is_empty(),
        Value::Array(values) => !values.is_empty() && values.iter().all(is_full),
        Value::Object(fields) => fields.values().all(is_full),
        Value::Bool(_) | Value::Number(_) => true,
    }
}

fn agrees_with<Type: Serialize + DeserializeOwned>(name: &str) {
    let examples = listed(name);
    let kinds: Vec<_> = examples.iter().map(kind_of).collect();
    assert_eq!(kinds, kinds_known_to::<Type>(&examples[0]), "{name}");
    for example in examples {
        let again = read_and_written_again::<Type>(&example);
        assert_eq!(again, example, "a field of {name}");
        assert!(is_full(&example), "something is left out in {example}");
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::{
        Answer, Control, ElementRole, ElementState, FileState, Icon, KeyboardHolder, Modifier,
        Opens, Phase, Preference, Request, Role, Scheme, Sheet, Side, ThemeStep, Tick, Tone,
    };

    type Case = (&'static str, fn(&str));

    const TYPES: [Case; 20] = [
        ("requests", agrees_with::<Request>),
        ("answers", agrees_with::<Answer>),
        ("sheets", agrees_with::<Sheet>),
        ("controls", agrees_with::<Control>),
        ("values", agrees_with::<crate::Value>),
        ("icons", agrees_with::<Icon>),
        ("fileStates", agrees_with::<FileState>),
        ("phases", agrees_with::<Phase>),
        ("roles", agrees_with::<Role>),
        ("ticks", agrees_with::<Tick>),
        ("schemes", agrees_with::<Scheme>),
        ("sides", agrees_with::<Side>),
        ("opens", agrees_with::<Opens>),
        ("tones", agrees_with::<Tone>),
        ("themeSteps", agrees_with::<ThemeStep>),
        ("elementRoles", agrees_with::<ElementRole>),
        ("elementStates", agrees_with::<ElementState>),
        ("modifiers", agrees_with::<Modifier>),
        ("preferences", agrees_with::<Preference>),
        ("keyboardHolders", agrees_with::<KeyboardHolder>),
    ];

    #[test]
    fn the_file_has_the_kinds_and_fields_of_the_types_with_a_full_example_of_each() {
        for (name, agrees) in TYPES {
            agrees(name);
        }
    }

    #[test]
    fn the_file_lists_nothing_that_is_not_compared() {
        let file: Value = serde_json::from_str(FILE).unwrap();
        let mut names = TYPES.map(|(name, _)| name);
        names.sort_unstable();
        let mut listed: Vec<_> = file.as_object().unwrap().keys().collect();
        listed.sort_unstable();
        assert_eq!(listed, names);
    }
}
