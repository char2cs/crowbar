const CRLF: &str = "\r\n";
const LF: &str = "\n";

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum LineEnding {
    Lf,
    CrLf,
}

impl LineEnding {
    pub(crate) fn of(text: &str) -> Self {
        let breaks = text.matches(LF).count();
        let paired = text.matches(CRLF).count() == breaks;
        let single = !text.contains("\r\r\n");
        let uniform = breaks > 0 && paired && single;
        if uniform {
            return Self::CrLf;
        }
        Self::Lf
    }

    pub(crate) fn hold(
        self,
        text: &str,
    ) -> String {
        match self {
            Self::Lf => text.to_owned(),
            Self::CrLf => text.replace(CRLF, LF),
        }
    }

    pub(crate) fn restore(
        self,
        held: &str,
    ) -> String {
        match self {
            Self::Lf => held.to_owned(),
            Self::CrLf => self.hold(held).replace(LF, CRLF),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const CASES: [(&str, LineEnding, &str); 6] = [
        ("one\ntwo\n", LineEnding::Lf, "one\ntwo\n"),
        ("one\r\ntwo\r\n", LineEnding::CrLf, "one\ntwo\n"),
        ("one\r\ntwo", LineEnding::CrLf, "one\ntwo"),
        ("one\r\ntwo\n", LineEnding::Lf, "one\r\ntwo\n"),
        ("one\r\r\n", LineEnding::Lf, "one\r\r\n"),
        ("one", LineEnding::Lf, "one"),
    ];

    #[test]
    fn a_text_is_held_and_given_back_byte_for_byte() {
        for (disk, ending, held) in CASES {
            assert_eq!(LineEnding::of(disk), ending, "{disk:?}");
            assert_eq!(ending.hold(disk), held, "{disk:?}");
            assert_eq!(ending.restore(held), disk, "{disk:?}");
        }
    }

    #[test]
    fn a_pasted_windows_break_is_not_doubled() {
        assert_eq!(LineEnding::CrLf.restore("a\r\nb\n"), "a\r\nb\r\n");
    }
}
