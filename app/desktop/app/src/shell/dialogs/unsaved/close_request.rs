use crate::shell::dialogs::unsaved::closing::Closing;

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct CloseRequest {
    pub(crate) closing: Closing,
    pub(crate) gone: Vec<String>,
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
}
