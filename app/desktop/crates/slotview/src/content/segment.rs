use serde::Deserialize;

use crate::Tone;

#[derive(Clone, Debug, Deserialize, Eq, PartialEq)]
pub struct Segment {
    pub text: String,
    pub tone: Tone,
    pub mono: bool,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_segment_reads_its_three_fields() {
        let segment =
            serde_json::from_str::<Segment>(r#"{"text":"+12","tone":"positive","mono":true}"#);
        assert_eq!(
            segment.ok(),
            Some(Segment {
                text: "+12".to_owned(),
                tone: Tone::Positive,
                mono: true,
            }),
            "segment fields"
        );
    }

    #[test]
    fn a_segment_without_a_tone_is_rejected() {
        assert!(
            serde_json::from_str::<Segment>(r#"{"text":"x","mono":false}"#).is_err(),
            "tone is required"
        );
    }
}
