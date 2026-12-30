#[repr(C)]
#[derive(Debug)]
pub(crate) struct Answer {
    pub(super) bytes: *const u8,
    pub(super) length: usize,
}

impl Answer {
    pub(super) fn none() -> Self {
        Self::of("")
    }

    pub(super) fn of(text: &str) -> Self {
        Self {
            bytes: text.as_ptr(),
            length: text.len(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn an_answer_is_as_long_as_its_bytes() {
        assert_eq!(Answer::of("a row").length, 5);
        assert_eq!(Answer::none().length, 0);
    }
}
