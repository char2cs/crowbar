#[derive(Debug, Clone, PartialEq, Eq, thiserror::Error)]
pub enum ModalParamsRefused {
    #[error("the modal asks for more than 8 parameters")]
    TooMany,
    #[error("a modal parameter is longer than 256 bytes")]
    TooLong,
    #[error("the modal names the parameter {0:?}, which is not folder, thread or space")]
    Unknown(String),
}
