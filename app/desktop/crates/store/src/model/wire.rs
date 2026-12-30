use serde::de::DeserializeOwned;
use serde::{Deserialize, Deserializer};
use serde_json::Value;

pub(crate) fn list<'de, D, T>(deserializer: D) -> Result<Vec<T>, D::Error>
where
    D: Deserializer<'de>,
    T: DeserializeOwned,
{
    let items = elements(Value::deserialize(deserializer)?);
    Ok(items.into_iter().filter_map(read).collect())
}

pub(crate) fn field<'de, D, T>(deserializer: D) -> Result<T, D::Error>
where
    D: Deserializer<'de>,
    T: DeserializeOwned + Default,
{
    let value = Value::deserialize(deserializer)?;
    if value.is_null() {
        return Ok(T::default());
    }
    Ok(read(value).unwrap_or_default())
}

fn elements(value: Value) -> Vec<Value> {
    match value {
        Value::Array(items) => items,
        Value::Null => Vec::new(),
        other => {
            tracing::warn!(value = %other, "a list the engine sent is left out: it is not a list");
            Vec::new()
        },
    }
}

fn read<T: DeserializeOwned>(value: Value) -> Option<T> {
    match T::deserialize(value) {
        Ok(read) => Some(read),
        Err(error) => {
            tracing::warn!(%error, "a value the engine sent is left out");
            None
        },
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[derive(Debug, Default, PartialEq, Deserialize)]
    #[serde(default)]
    struct Held {
        #[serde(deserialize_with = "list")]
        items: Vec<u32>,
        #[serde(deserialize_with = "field")]
        flag: bool,
    }

    #[test]
    fn a_value_of_the_wrong_shape_is_left_out_and_the_rest_stays() {
        let cases = [
            ("{}", vec![], false),
            (r#"{"items":null,"flag":null}"#, vec![], false),
            (r#"{"items":7,"flag":"yes"}"#, vec![], false),
            (r#"{"items":[1,"two",3],"flag":true}"#, vec![1, 3], true),
        ];
        for (json, items, flag) in cases {
            let held: Held = serde_json::from_str(json).unwrap();
            assert_eq!(held, Held { items, flag }, "{json}");
        }
    }
}
