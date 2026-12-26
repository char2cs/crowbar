use std::time::Instant;

pub(crate) fn now() -> Instant {
    Instant::now()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_later_reading_is_never_earlier() {
        let first = now();
        assert!(now() >= first);
    }
}
