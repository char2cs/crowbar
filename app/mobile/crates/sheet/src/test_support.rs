use serde::Serialize;
use serde::de::DeserializeOwned;
use serde_json::{Value, json};

use crate::{
    Answer, Control, DeviceTrait, DropOperation, ElementRole, ElementState, FileState, Icon,
    KeyboardHolder, Link, Modifier, Opens, Phase, Request, Role, RunningFont, RunningTile,
    RunningTone, Scheme, Sheet, Symbol, ThemeStep, Tick, Tone,
};

#[derive(Clone, Copy)]
pub(crate) struct Drawing(pub(crate) &'static str);

impl From<Drawing> for String {
    fn from(drawing: Drawing) -> Self {
        drawing.0.to_owned()
    }
}

impl From<Drawing> for &'static [u8] {
    fn from(drawing: Drawing) -> Self {
        drawing.0.as_bytes()
    }
}

type Case = (&'static str, fn(&str));

pub(crate) const ASKED: [Case; 19] = [
    ("requests", agrees_with::<Request>),
    ("sheets", agrees_with::<Sheet>),
    ("controls", agrees_with::<Control>),
    ("icons", agrees_with::<Icon>),
    ("fileStates", agrees_with::<FileState>),
    ("roles", agrees_with::<Role>),
    ("ticks", agrees_with::<Tick>),
    ("schemes", agrees_with::<Scheme>),
    ("opens", agrees_with::<Opens>),
    ("tones", agrees_with::<Tone>),
    ("elementRoles", agrees_with::<ElementRole>),
    ("elementStates", agrees_with::<ElementState>),
    ("modifiers", agrees_with::<Modifier>),
    ("links", agrees_with::<Link>),
    ("dropOperations", agrees_with::<DropOperation>),
    ("runningTones", agrees_with::<RunningTone>),
    ("runningFonts", agrees_with::<RunningFont>),
    ("runningTiles", agrees_with::<RunningTile>),
    ("dotPatterns", are_names),
];

pub(crate) const ANSWERED: [Case; 7] = [
    ("answers", agrees_with::<Answer>),
    ("values", agrees_with::<crate::Value>),
    ("phases", agrees_with::<Phase>),
    ("themeSteps", agrees_with::<ThemeStep>),
    ("deviceTraits", agrees_with::<DeviceTrait>),
    ("keyboardHolders", agrees_with::<KeyboardHolder>),
    ("ownSymbols", are_symbols),
];

const FILE: &str = include_str!("../../../Tests/Contract/sheet.json");
const KIND: &str = "kind";
const UNHEARD: &str = "unheard";

pub(crate) fn names_in_the_file() -> Vec<String> {
    let file: Value = serde_json::from_str(FILE).unwrap();
    let mut names: Vec<_> = file.as_object().unwrap().keys().cloned().collect();
    names.sort_unstable();
    names
}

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

fn are_names(name: &str) {
    for own in listed(name) {
        assert_eq!(read_and_written_again::<String>(&own), own);
    }
}

fn are_symbols(name: &str) {
    for own in listed(name) {
        assert_eq!(read_and_written_again::<Symbol>(&own), own);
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
