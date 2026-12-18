use serde_json::Value;

use crate::health::halt::halted_step::HaltedStep;

const UNEXPLAINED: &str = "the daemon halted without saying why";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct HaltDetail {
    reason: Option<String>,
    message: String,
    step: Option<HaltedStep>,
    backup: Option<String>,
}

impl HaltDetail {
    pub fn parse(detail: Option<&Value>) -> Self {
        let field = |name: &str| detail.and_then(|d| d.get(name));
        let text = |name: &str| field(name).and_then(Value::as_str).map(str::to_owned);
        Self {
            reason: text("reason"),
            message: text("message").unwrap_or_else(|| UNEXPLAINED.to_owned()),
            step: field("step").and_then(HaltedStep::parse),
            backup: text("backup"),
        }
    }

    #[must_use]
    pub fn reason(&self) -> Option<&str> {
        self.reason.as_deref()
    }

    #[must_use]
    pub fn message(&self) -> &str {
        &self.message
    }

    #[must_use]
    pub fn step(&self) -> Option<&HaltedStep> {
        self.step.as_ref()
    }

    #[must_use]
    pub fn backup(&self) -> Option<&str> {
        self.backup.as_deref()
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    #[test]
    fn a_halt_that_says_nothing_readable_still_has_a_message() {
        let cases = [
            None,
            Some(Value::Null),
            Some(json!({})),
            Some(json!({"reason": 1, "message": 2, "step": "x", "backup": false})),
        ];
        for detail in cases {
            let halt = HaltDetail::parse(detail.as_ref());
            let unexplained = "the daemon halted without saying why";
            assert_eq!(halt.message(), unexplained, "{detail:?}");
            assert_eq!(
                (halt.reason(), halt.step(), halt.backup()),
                (None, None, None),
                "{detail:?}"
            );
        }
    }
}
