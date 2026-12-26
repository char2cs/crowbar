#[derive(Debug, Clone, PartialEq, Eq, thiserror::Error)]
pub enum ModalParamsRefused {
    #[error("the modal asks for more than 8 parameters")]
    TooMany,
    #[error("a modal parameter is longer than 256 bytes")]
    TooLong,
    #[error("the modal names the parameter {0:?}, which is not folder, thread or space")]
    Unknown(String),
    #[error("the item opens the modal {0:?}, which its extension does not declare")]
    Undeclared(String),
}

impl From<ModalParamsRefused> for sidebar::Error {
    fn from(refused: ModalParamsRefused) -> Self {
        Self::Refused {
            reason: refused.to_string(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_refusal_reaches_the_sidebar_as_its_sentence() {
        let cases = [
            (ModalParamsRefused::TooMany, "more than 8"),
            (ModalParamsRefused::TooLong, "256 bytes"),
            (ModalParamsRefused::Unknown("branch".into()), "branch"),
            (ModalParamsRefused::Undeclared("gone".into()), "gone"),
        ];
        for (refused, part) in cases {
            let error = sidebar::Error::from(refused);
            assert!(error.to_string().contains(part), "{error}");
        }
    }
}
