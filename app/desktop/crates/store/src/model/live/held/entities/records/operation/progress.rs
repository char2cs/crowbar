use serde::Deserialize;

const SEPARATOR: &str = " · ";

#[derive(Debug, Clone, PartialEq, Eq, Default, Deserialize)]
#[cfg_attr(test, derive(serde::Serialize))]
#[serde(default)]
pub(crate) struct Progress {
    pub(crate) percent: Option<u8>,
    pub(crate) text: String,
}

impl Progress {
    pub(crate) fn detail(&self) -> Option<String> {
        let percent = self.percent.map(|percent| format!("{percent}%"));
        let words: Vec<&str> = self.text.split_whitespace().collect();
        let text = Some(words.join(" ")).filter(|text| !text.is_empty());
        let parts: Vec<String> = percent.into_iter().chain(text).collect();
        Some(parts.join(SEPARATOR)).filter(|detail| !detail.is_empty())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (Option<u8>, &'static str, Option<&'static str>);

    const CASES: [Case; 5] = [
        (None, "", None),
        (Some(42), "cloning", Some("42% · cloning")),
        (Some(0), "", Some("0%")),
        (None, "cloning", Some("cloning")),
        (None, "cloning\n  objects\r", Some("cloning objects")),
    ];

    fn said(
        percent: Option<u8>,
        text: &str,
    ) -> Progress {
        let text = text.to_owned();
        Progress { percent, text }
    }

    #[test]
    fn progress_reads_as_one_line_of_what_the_daemon_said() {
        for (percent, text, expected) in CASES {
            let progress = said(percent, text);
            assert_eq!(progress.detail().as_deref(), expected, "{text:?}");
        }
    }
}
