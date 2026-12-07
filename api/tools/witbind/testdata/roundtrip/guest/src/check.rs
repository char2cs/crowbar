use crate::crowbar::extension::types::Error;

pub struct Mismatch(pub &'static str);

pub type Outcome = Result<(), Mismatch>;

pub fn check<T: PartialEq>(label: &'static str, got: T, want: T) -> Outcome {
    if got == want {
        return Ok(());
    }
    Err(Mismatch(label))
}

pub fn failure(mismatch: Mismatch) -> Error {
    Error::Failed(format!("mismatch: {}", mismatch.0))
}
