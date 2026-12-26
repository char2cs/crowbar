use serde::Deserialize;

use crate::footer::views::footer_view::FooterView;

#[derive(Debug, Clone, PartialEq, Eq, Deserialize)]
pub(crate) struct AnswerView {
    pub(crate) extension: String,
    pub(crate) status: String,
    #[serde(default)]
    pub(crate) footer: Option<FooterView>,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn an_answer_decodes_with_or_without_a_footer() {
        let answers: Vec<AnswerView> = serde_json::from_str(
            r#"[{"extension":"git","status":"pending"},{"extension":"wf","status":"ready","footer":{"fields":[],"submit":"wf.go"}}]"#,
        )
        .unwrap();
        assert_eq!(answers[0].footer, None);
        assert_eq!(
            answers[1]
                .footer
                .as_ref()
                .map(|footer| footer.submit.as_str()),
            Some("wf.go")
        );
    }
}
