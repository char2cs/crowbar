use serde_json::Value;

use crate::link::hello::answer::Answer;
use crate::link::hello::{CLIENT_FEATURES, CLIENT_REVISION};

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum Handshake {
    Welcomed(Vec<String>),
    UpdateRequired,
}

impl Handshake {
    pub(crate) fn of(data: Value) -> Self {
        let Ok(answer) = serde_json::from_value::<Answer>(data) else {
            return Self::UpdateRequired;
        };
        if CLIENT_REVISION < answer.min_client_revision {
            return Self::UpdateRequired;
        }
        let shared = answer
            .features
            .into_iter()
            .filter(|feature| CLIENT_FEATURES.contains(&feature.as_str()))
            .collect();
        Self::Welcomed(shared)
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn an_answer_is_welcomed_with_the_shared_features_unless_the_app_is_too_old() {
        let cases = [
            (
                json!({"min-client-revision": 1, "features": ["constraints", "x"]}),
                Handshake::Welcomed(vec!["constraints".to_owned()]),
            ),
            (
                json!({"min-client-revision": 2, "features": ["constraints"]}),
                Handshake::UpdateRequired,
            ),
            (json!("<html>"), Handshake::UpdateRequired),
        ];
        for (data, expected) in cases {
            assert_eq!(Handshake::of(data), expected);
        }
    }
}
