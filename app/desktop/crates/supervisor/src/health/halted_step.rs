use serde_json::Value;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct HaltedStep {
    number: u32,
    name: String,
}

impl HaltedStep {
    pub(crate) fn parse(step: &Value) -> Option<Self> {
        let number = step
            .get("number")
            .and_then(Value::as_u64)
            .and_then(|n| u32::try_from(n).ok())?;
        let name = match step.get("name").and_then(Value::as_str) {
            Some(name) if !name.is_empty() => name.to_owned(),
            _ => format!("step {number}"),
        };
        Some(Self { number, name })
    }

    #[must_use]
    pub fn number(&self) -> u32 {
        self.number
    }

    #[must_use]
    pub fn name(&self) -> &str {
        &self.name
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn a_step_is_its_number_and_its_name_or_else_is_called_by_its_number() {
        let cases = [
            (
                json!({"number": 6, "name": "chat-ledger"}),
                Some((6, "chat-ledger")),
            ),
            (json!({"number": 4}), Some((4, "step 4"))),
            (json!({"number": 4, "name": ""}), Some((4, "step 4"))),
            (json!({"name": "chat-ledger"}), None),
            (json!({"number": "6", "name": "a"}), None),
            (json!({"number": -1, "name": "a"}), None),
            (json!("chat-ledger"), None),
        ];
        for (body, expected) in cases {
            let step = HaltedStep::parse(&body);
            let read = step.as_ref().map(|s| (s.number(), s.name()));
            assert_eq!(read, expected, "{body}");
        }
    }
}
