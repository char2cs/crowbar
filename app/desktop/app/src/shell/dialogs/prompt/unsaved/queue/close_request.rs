use crate::shell::dialogs::prompt::unsaved::dialog::closing::Closing;

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct CloseRequest {
    pub(crate) closing: Closing,
    pub(crate) gone: Vec<String>,
}

impl CloseRequest {
    pub(super) fn also_left(
        &mut self,
        gone: Vec<String>,
    ) {
        let new: Vec<String> = gone
            .into_iter()
            .filter(|space| !self.gone.contains(space))
            .collect();
        self.gone.extend(new);
    }
}

impl From<Closing> for CloseRequest {
    fn from(closing: Closing) -> Self {
        Self {
            closing,
            gone: Vec::new(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_close_that_nothing_left_for_names_no_gone_space() {
        let request = CloseRequest::from(Closing::Window);
        assert_eq!(request.closing, Closing::Window);
        assert!(request.gone.is_empty(), "{:?}", request.gone);
    }

    #[test]
    fn a_request_remembers_each_space_it_left_once() {
        let mut request = CloseRequest::from(Closing::Window);
        request.also_left(vec!["a".to_owned()]);
        request.also_left(vec!["b".to_owned(), "a".to_owned()]);
        assert_eq!(request.gone, ["a", "b"]);
    }
}
