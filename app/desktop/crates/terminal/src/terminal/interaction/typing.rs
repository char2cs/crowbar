use alacritty_terminal::grid::Dimensions as _;

use crate::readout::hyperlink::LogicalLine;
use crate::terminal::Terminal;

const LINE_BREAK: &str = "\n";

impl Terminal {
    #[must_use]
    pub fn text_before_cursor(&self) -> String {
        let cursor = &self.term.grid().cursor;
        let (line, column) = (cursor.point.line, cursor.point.column.0);
        if column == 0 {
            let above = (line > self.term.topmost_line()).then_some(LINE_BREAK);
            return above.unwrap_or_default().to_owned();
        }
        let whole = LogicalLine::around(&self.term, line);
        let end = whole
            .offset_of(line, column)
            .filter(|_| !cursor.input_needs_wrap);
        let before = end.and_then(|end| whole.text.get(..end));
        before.unwrap_or(&whole.text).to_owned()
    }
}

#[cfg(test)]
mod tests {
    use crate::test_support::terminal_showing;

    #[test]
    fn what_stands_before_the_cursor_is_read_from_the_grid() {
        type Case = (&'static str, &'static str, &'static str);
        const CASES: &[Case] = &[
            ("a blank screen", "", ""),
            ("a prompt keeps its space", "$ ", "$ "),
            ("emoji and Chinese", "$ 你好😀", "$ 你好😀"),
            ("only up to the cursor", "$ abc\x1b[2D", "$ a"),
            ("a new line", "one\r\n", "\n"),
            ("a line that wraps", "0123456789ab", "0123456789ab"),
            ("a full row", "0123456789", "0123456789"),
        ];
        for (name, output, want) in CASES {
            let terminal = terminal_showing(output, 10, 4);
            assert_eq!(terminal.text_before_cursor(), *want, "{name}");
        }
    }
}
