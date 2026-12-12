use gpui::SharedString;

#[derive(Clone, Debug, Eq, PartialEq)]
pub struct Prompt {
    pub title: SharedString,
    pub submit: SharedString,
}

impl Prompt {
    pub fn new(
        title: &str,
        submit: &str,
    ) -> Self {
        Self {
            title: SharedString::from(title.to_owned()),
            submit: SharedString::from(submit.to_owned()),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_prompt_carries_the_title_and_submit_it_was_given() {
        let prompt = Prompt::new("Add folder", "Add");
        assert_eq!(
            (prompt.title.as_ref(), prompt.submit.as_ref()),
            ("Add folder", "Add")
        );
    }
}
