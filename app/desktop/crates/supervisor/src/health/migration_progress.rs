use serde_json::Value;

use crate::health::halted_step::HaltedStep;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct MigrationProgress {
    number: u32,
    step: String,
    index: u32,
    total: u32,
}

impl MigrationProgress {
    pub(crate) fn parse(detail: &Value) -> Option<Self> {
        let count = |name: &str| {
            detail
                .get(name)
                .and_then(Value::as_u64)
                .and_then(|n| u32::try_from(n).ok())
        };
        let step = detail.get("step").and_then(HaltedStep::parse)?;
        Some(Self {
            number: step.number(),
            step: step.name().to_owned(),
            index: count("index")?,
            total: count("total")?,
        })
    }

    #[must_use]
    pub fn number(&self) -> u32 {
        self.number
    }

    #[must_use]
    pub fn step(&self) -> &str {
        &self.step
    }

    #[must_use]
    pub fn index(&self) -> u32 {
        self.index
    }

    #[must_use]
    pub fn total(&self) -> u32 {
        self.total
    }
}

#[cfg(test)]
mod tests {
    use serde_json::json;

    use super::*;

    const FIXTURE: &str =
        include_str!("../../../../../../api/internal/core/bootgate/testdata/health-migrating.json");

    fn detail(body: &Value) -> &Value {
        &body["data"]["detail"]
    }

    #[test]
    fn the_daemons_own_migrating_answer_reads_as_step_two_of_five() {
        let body: Value = serde_json::from_str(FIXTURE).unwrap();
        let progress = MigrationProgress::parse(detail(&body)).unwrap();
        assert_eq!(progress.step(), "workspace-paths-table");
        assert_eq!(progress.number(), 2);
        assert_eq!((progress.index(), progress.total()), (1, 5));
    }

    #[test]
    fn a_step_without_a_name_is_called_by_its_number() {
        let detail = json!({"step": {"number": 4}, "index": 3, "total": 5});
        assert_eq!(MigrationProgress::parse(&detail).unwrap().step(), "step 4");
        let blank = json!({"step": {"number": 4, "name": ""}, "index": 3, "total": 5});
        assert_eq!(MigrationProgress::parse(&blank).unwrap().step(), "step 4");
    }

    #[test]
    fn no_step_yet_is_no_progress() {
        let cases = [
            Value::Null,
            json!({}),
            json!({"phase": "pre-open"}),
            json!({"step": "x", "index": 1, "total": 2}),
            json!({"step": {"number": 1, "name": "a"}, "index": "1", "total": 2}),
            json!({"step": {"number": 1, "name": "a"}, "index": 1}),
            json!({"step": {"number": 1, "name": "a"}, "index": -1, "total": 2}),
            json!({"step": {"name": "a"}, "index": 1, "total": 2}),
        ];
        for case in cases {
            assert_eq!(MigrationProgress::parse(&case), None, "{case}");
        }
    }
}
