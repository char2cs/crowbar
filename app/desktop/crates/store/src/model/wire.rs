use serde::de::DeserializeOwned;
use serde::{Deserialize, Deserializer};
use serde_json::Value;

pub(crate) fn list<'de, D, T>(deserializer: D) -> Result<Vec<T>, D::Error>
where
    D: Deserializer<'de>,
    T: DeserializeOwned,
{
    let value = Value::deserialize(deserializer)?;
    let Value::Array(items) = value else {
        if !value.is_null() {
            tracing::warn!(%value, "a list the engine sent is left out: it is not a list");
        }
        return Ok(Vec::new());
    };
    Ok(items.into_iter().filter_map(read).collect())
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
    }

    #[test]
    fn a_value_of_the_wrong_shape_is_left_out_and_the_rest_stays() {
        let cases = [
            ("{}", vec![]),
            (r#"{"items":null}"#, vec![]),
            (r#"{"items":7}"#, vec![]),
            (r#"{"items":[1,"two",3]}"#, vec![1, 3]),
        ];
        for (json, items) in cases {
            let held: Held = serde_json::from_str(json).unwrap();
            assert_eq!(held, Held { items }, "{json}");
        }
    }
}
