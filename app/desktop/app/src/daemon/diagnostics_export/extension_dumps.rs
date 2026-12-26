use std::path::Path;

use diagnostics::Bundle;
use serde_json::{Map, Value, json};

use super::dump;
use super::dump_error::DumpError;

const LIST_NAME: &str = "extensions.json";
const METRICS_NAME: &str = "extension-metrics.json";
const LIST_PATH: &str = "/v1/extensions";

pub(super) async fn add(
    bundle: &mut Bundle,
    socket: &Path,
) {
    let answered = dump(socket, LIST_PATH).await;
    let listed = match answered.and_then(|body| listing(&body)) {
        Ok(listed) => listed,
        Err(error) => {
            bundle.add_missing(LIST_NAME, &error.to_string());
            bundle.add_missing(METRICS_NAME, &error.to_string());
            return;
        },
    };
    add_json(bundle, LIST_NAME, &Value::Array(listed.clone()));
    let metrics = metrics(bundle, socket, &listed).await;
    add_json(bundle, METRICS_NAME, &Value::Object(metrics));
}

fn listing(body: &[u8]) -> Result<Vec<Value>, DumpError> {
    let answer: Value = serde_json::from_slice(body)?;
    let records = answer
        .pointer("/data/extensions")
        .and_then(Value::as_array)
        .ok_or(DumpError::Lacks("extension list"))?;
    Ok(records.iter().map(named).collect())
}

fn named(record: &Value) -> Value {
    let field = |name| record.get(name).cloned().unwrap_or_default();
    json!({"id": field("id"), "version": field("version"), "state": field("state")})
}

async fn metrics(
    bundle: &mut Bundle,
    socket: &Path,
    listed: &[Value],
) -> Map<String, Value> {
    let mut held = Map::new();
    let ids = listed
        .iter()
        .filter_map(|record| record.get("id").and_then(Value::as_str));
    for id in ids {
        let status = status_of(socket, id).await;
        keep(bundle, &mut held, id, status);
    }
    held
}

fn keep(
    bundle: &mut Bundle,
    held: &mut Map<String, Value>,
    id: &str,
    status: Result<Value, DumpError>,
) {
    match status {
        Ok(status) => drop(held.insert(id.to_owned(), status)),
        Err(error) => bundle.add_missing(&format!("{METRICS_NAME} ({id})"), &error.to_string()),
    }
}

async fn status_of(
    socket: &Path,
    id: &str,
) -> Result<Value, DumpError> {
    data(&dump(socket, &format!("/v1/ext/{id}/status")).await?)
}

fn data(body: &[u8]) -> Result<Value, DumpError> {
    let mut answer: Value = serde_json::from_slice(body)?;
    let status = answer.get_mut("data").ok_or(DumpError::Lacks("status"))?;
    Ok(status.take())
}

fn add_json(
    bundle: &mut Bundle,
    name: &str,
    value: &Value,
) {
    bundle.add_bytes(name, value.to_string().into_bytes());
}

#[cfg(test)]
mod tests {
    use super::*;

    const LISTED: &str = r#"{"success":true,"data":{"extensions":[{"id":"git","version":"1","state":"running","digest":"d","status":[{"text":"token"}]}]}}"#;

    struct Case {
        name: &'static str,
        body: &'static str,
        kept: Option<&'static str>,
    }

    const CASES: &[Case] = &[
        Case {
            name: "only the id, version and state are kept",
            body: LISTED,
            kept: Some(r#"[{"id":"git","state":"running","version":"1"}]"#),
        },
        Case {
            name: "an answer without a list is an error",
            body: r#"{"success":false}"#,
            kept: None,
        },
        Case {
            name: "an answer that is not JSON is an error",
            body: "starting",
            kept: None,
        },
    ];

    #[test]
    fn the_listing_keeps_no_more_than_it_names() {
        for case in CASES {
            let kept = listing(case.body.as_bytes()).ok().map(Value::Array);
            let expected: Option<Value> = case.kept.map(|text| serde_json::from_str(text).unwrap());
            assert_eq!(kept, expected, "{}", case.name);
        }
        let status = data(br#"{"data":{"restarts":1}}"#).ok();
        assert_eq!(status, Some(json!({"restarts": 1})));
    }
}
