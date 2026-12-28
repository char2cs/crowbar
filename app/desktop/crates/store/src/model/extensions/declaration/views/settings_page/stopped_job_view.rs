use serde::Deserialize;
use settings::{Line, Tone};

#[derive(Debug, Clone, PartialEq, Deserialize)]
pub struct StoppedJobView {
    pub name: String,
    pub reason: String,
}

impl StoppedJobView {
    pub(crate) fn line(&self) -> Line {
        let Self { name, reason } = self;
        let text = format!("Switched off after crashing 3 times: {name} ({reason})");
        Line::plain(text).toned(Tone::Warning)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_job_that_was_switched_off_is_named_with_what_stopped_it() {
        let job: StoppedJobView =
            serde_json::from_str(r#"{"name":"fs.changed in /one","reason":"out of CPU time"}"#)
                .unwrap();
        let line = job.line();
        assert_eq!(
            (line.text(), line.tone()),
            (
                "Switched off after crashing 3 times: fs.changed in /one (out of CPU time)",
                Tone::Warning
            )
        );
    }
}
