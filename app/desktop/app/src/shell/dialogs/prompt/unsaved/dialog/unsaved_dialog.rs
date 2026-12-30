use editorview::FileQuestion;

use crate::shell::dialogs::prompt::unsaved::queue::close_choice::CloseChoice;

pub(crate) fn native_request(names: Vec<String>) -> webview::AlertRequest {
    let question = FileQuestion::Unsaved { names };
    let button = |label: &str, role| webview::AlertButton {
        label: label.to_owned(),
        role,
    };
    webview::AlertRequest {
        title: question.title(),
        message: question.message(),
        buttons: vec![
            button("Cancel", webview::AlertRole::Cancel),
            button("Discard", webview::AlertRole::Destructive),
            button(question.agreement(), webview::AlertRole::Accept),
        ],
    }
}

pub(crate) const fn choice_of(pressed: Option<usize>) -> CloseChoice {
    match pressed {
        Some(1) => CloseChoice::Discard,
        Some(2) => CloseChoice::Save,
        _ => CloseChoice::Cancel,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_button_does_what_it_says() {
        let request = native_request(vec!["a.rs".to_owned()]);
        let said = "a.rs has unsaved changes. Do you want to save before closing?";
        assert_eq!(request.message, said);
        let cases = [
            ("Cancel", CloseChoice::Cancel),
            ("Discard", CloseChoice::Discard),
            ("Save", CloseChoice::Save),
        ];
        assert_eq!(request.buttons.len(), cases.len());
        for (index, (label, choice)) in cases.into_iter().enumerate() {
            assert_eq!(request.buttons[index].label, label);
            assert_eq!(choice_of(Some(index)), choice, "{label}");
        }
    }
}
