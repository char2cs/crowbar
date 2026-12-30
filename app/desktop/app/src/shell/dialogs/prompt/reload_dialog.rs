use editorview::FileQuestion;

pub(crate) const OK: Option<usize> = Some(1);

pub(crate) fn native_request(name: String) -> webview::AlertRequest {
    let question = FileQuestion::Reload { name };
    let button = |label: &str, role| webview::AlertButton {
        label: label.to_owned(),
        role,
    };
    webview::AlertRequest {
        title: question.title(),
        message: question.message(),
        buttons: vec![
            button("Cancel", webview::AlertRole::Cancel),
            button(question.agreement(), webview::AlertRole::Accept),
        ],
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn the_button_after_cancel_reloads() {
        let request = native_request("README.md".to_owned());
        let said = "Discard unsaved changes to README.md and reload it from disk?";
        assert_eq!(request.message, said);
        let agreed = OK.and_then(|index| request.buttons.get(index));
        assert_eq!(agreed.map(|button| button.label.as_str()), Some("OK"));
    }
}
