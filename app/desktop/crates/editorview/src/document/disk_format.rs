use gpui_kit::base::input::Rope;

const CRLF: &str = "\r\n";
const LF: &str = "\n";
const BYTE_ORDER_MARK: &str = "\u{feff}";

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) struct DiskFormat {
    mark: &'static str,
    newline: &'static str,
}

impl DiskFormat {
    pub(crate) fn of(text: &str) -> Self {
        Self {
            mark: mark_of(text),
            newline: newline_of(text),
        }
    }

    pub(crate) fn hold(
        self,
        text: &str,
    ) -> String {
        let unmarked = text.strip_prefix(self.mark).unwrap_or(text);
        unmarked.replace(self.newline, LF)
    }

    pub(crate) fn writes_alike(
        self,
        held: &Rope,
        other: &Rope,
    ) -> bool {
        let folded = self.newline == CRLF;
        folded && self.restore(&held.to_string()) == self.restore(&other.to_string())
    }

    pub(crate) fn restore(
        self,
        held: &str,
    ) -> String {
        let lines = held.replace(self.newline, LF).replace(LF, self.newline);
        format!("{}{lines}", self.mark)
    }
}

pub(crate) fn fold_breaks(text: &str) -> String {
    text.replace(CRLF, LF).replace('\r', LF)
}

fn mark_of(text: &str) -> &'static str {
    if text.starts_with(BYTE_ORDER_MARK) {
        return BYTE_ORDER_MARK;
    }
    ""
}

fn newline_of(text: &str) -> &'static str {
    let breaks = text.matches(LF).count();
    let paired = text.matches(CRLF).count() == breaks;
    let single = !text.contains("\r\r\n");
    let uniform = breaks > 0 && paired && single;
    if uniform {
        return CRLF;
    }
    LF
}

#[cfg(test)]
mod tests {
    use super::*;

    const CASES: [(&str, &str); 8] = [
        ("one\ntwo\n", "one\ntwo\n"),
        ("one\r\ntwo\r\n", "one\ntwo\n"),
        ("one\r\ntwo", "one\ntwo"),
        ("one\r\ntwo\n", "one\r\ntwo\n"),
        ("one\r\r\n", "one\r\r\n"),
        ("\u{feff}one\r\ntwo\r\n", "one\ntwo\n"),
        ("\u{feff}", ""),
        ("one", "one"),
    ];

    #[test]
    fn a_text_is_held_and_given_back_byte_for_byte() {
        for (disk, held) in CASES {
            let format = DiskFormat::of(disk);
            assert_eq!(format.hold(disk), held, "{disk:?}");
            assert_eq!(format.restore(held), disk, "{disk:?}");
        }
    }

    #[test]
    fn a_pasted_windows_break_is_not_doubled() {
        let format = DiskFormat::of("a\r\n");
        assert_eq!(format.restore("a\r\nb\n"), "a\r\nb\r\n");
    }
}
