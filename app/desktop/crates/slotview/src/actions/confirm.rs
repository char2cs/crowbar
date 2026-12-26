use serde::Deserialize;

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
}
