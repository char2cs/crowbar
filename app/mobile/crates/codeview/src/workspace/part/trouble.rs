use std::fmt::Display;

pub(crate) trait Trouble<T> {
    fn or_tell(
        self,
        what: &'static str,
    ) -> Option<T>;
}

impl<T, E: Display> Trouble<T> for Result<T, E> {
    fn or_tell(
        self,
        what: &'static str,
    ) -> Option<T> {
        self.inspect_err(|error| tracing::warn!(%error, what)).ok()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn what_failed_is_told_and_what_worked_goes_on() {
        let worked: Result<u8, String> = Ok(1);
        let failed: Result<u8, String> = Err("no".to_owned());
        assert_eq!(worked.or_tell("counting"), Some(1));
        assert_eq!(failed.or_tell("counting"), None);
    }
}
