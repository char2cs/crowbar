use serde::Deserialize;
use ui::{AlertButton, AlertRequest, AlertRole};

const CANCEL: &str = "Cancel";
const FALLBACK_LABEL: &str = "Confirm";

#[derive(Clone, Debug, Default, Deserialize, Eq, PartialEq)]
#[serde(rename_all = "camelCase")]
pub struct Confirm {
    #[serde(default)]
    pub title: String,
    #[serde(default)]
    pub body: String,
    #[serde(default)]
    pub confirm_label: String,
    #[serde(default)]
    pub destructive: bool,
}

fn fill(
    text: &str,
    params: &[(String, String)],
) -> String {
    params
        .iter()
        .fold(text.to_owned(), |filled, (name, value)| {
            filled.replace(&format!("{{{name}}}"), value)
        })
}

impl Confirm {
    #[must_use]
    pub fn filled(
        &self,
        params: &[(String, String)],
    ) -> Self {
        Self {
            title: fill(&self.title, params),
            body: fill(&self.body, params),
            ..self.clone()
        }
    }

    fn role(&self) -> AlertRole {
        if self.destructive {
            return AlertRole::Destructive;
        }
        AlertRole::Accept
    }

    pub fn request(&self) -> AlertRequest {
        let label = Some(self.confirm_label.as_str())
            .filter(|label| !label.is_empty())
            .unwrap_or(FALLBACK_LABEL);
        AlertRequest::confirm(
            self.title.clone(),
            self.body.clone(),
            CANCEL,
            AlertButton::new(label.to_owned(), self.role()),
        )
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn detach() -> Confirm {
        Confirm {
            title: "Detach to manage {branch}".to_owned(),
            body: "{checkout} moves to a detached HEAD.".to_owned(),
            confirm_label: "Detach".to_owned(),
            destructive: false,
        }
    }

    fn destructive() -> Confirm {
        Confirm {
            destructive: true,
            ..detach()
        }
    }

    fn pair(
        name: &str,
        value: &str,
    ) -> (String, String) {
        (name.to_owned(), value.to_owned())
    }

    #[test]
    fn placeholders_are_filled_from_the_pushed_params() {
        let cases = [
            (
                "both fields",
                vec![pair("branch", "feat"), pair("checkout", "/w/repo")],
                "Detach to manage feat",
                "/w/repo moves to a detached HEAD.",
            ),
            (
                "unknown stays",
                vec![pair("branch", "feat")],
                "Detach to manage feat",
                "{checkout} moves to a detached HEAD.",
            ),
            (
                "no params",
                vec![],
                "Detach to manage {branch}",
                "{checkout} moves to a detached HEAD.",
            ),
        ];
        for (name, params, title, body) in cases {
            let filled = detach().filled(&params);
            let words = (filled.title.as_str(), filled.body.as_str());
            assert_eq!(words, (title, body), "{name}");
        }
    }

    #[test]
    fn the_request_cancels_first_and_paints_destructive_red() {
        let unlabelled = Confirm {
            confirm_label: String::new(),
            ..detach()
        };
        let cases = [
            ("plain", detach(), AlertRole::Accept, "Detach"),
            (
                "destructive",
                destructive(),
                AlertRole::Destructive,
                "Detach",
            ),
            ("no label", unlabelled, AlertRole::Accept, FALLBACK_LABEL),
        ];
        for (name, confirm, role, label) in cases {
            let request = confirm.request();
            let go = request
                .buttons
                .get(AlertRequest::GO)
                .map(|button| (button.label.as_ref(), button.role));
            let first = request.buttons.first().map(|button| button.role);
            assert_eq!(go, Some((label, role)), "{name}");
            assert_eq!(first, Some(AlertRole::Cancel), "{name}");
        }
    }
}
