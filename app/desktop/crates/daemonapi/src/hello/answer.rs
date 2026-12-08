use serde::Deserialize;

#[derive(Debug, Deserialize)]
pub(super) struct Answer {
    #[serde(rename = "min-client-revision")]
    pub(super) min_client_revision: u32,
    #[serde(default)]
    pub(super) features: Vec<String>,
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn a_hello_reads_its_window_and_features_and_ignores_the_rest() {
        let full = json!({
            "engine-version": "1.2.3",
            "api-revision": 1,
            "min-client-revision": 1,
            "features": ["pane-modal"],
            "wit-worlds": ["crowbar:extension@1.0.0"],
        });
        let bare = json!({"min-client-revision": 2});
        let cases = [(full, 1, vec!["pane-modal"]), (bare, 2, vec![])];
        for (value, minimum, features) in cases {
            let answer: Answer = serde_json::from_value(value).unwrap();
            assert_eq!(answer.min_client_revision, minimum);
            assert_eq!(answer.features, features);
        }
    }

    #[test]
    fn an_answer_without_a_window_is_not_a_hello() {
        let cases = [
            json!({}),
            json!(null),
            json!("<html>"),
            json!({"features": []}),
        ];
        for value in cases {
            assert!(serde_json::from_value::<Answer>(value).is_err());
        }
    }
}
