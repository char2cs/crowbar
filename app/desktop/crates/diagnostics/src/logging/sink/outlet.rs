use std::io::{self, Write};

const LOST_LINES: &[u8] = b"some log lines before this one were lost\n";

pub(crate) struct Outlet {
    writer: Box<dyn Write + Send>,
    lost: bool,
}

impl Outlet {
    pub(crate) fn new(writer: impl Write + Send + 'static) -> Self {
        Self {
            writer: Box::new(writer),
            lost: false,
        }
    }

    pub(crate) fn say(
        &mut self,
        line: &[u8],
    ) {
        self.lost = self.put(line).is_err();
    }

    pub(crate) fn flush(&mut self) {
        let flushed = self.writer.flush();
        self.lost |= flushed.is_err();
    }

    fn put(
        &mut self,
        line: &[u8],
    ) -> io::Result<()> {
        if self.lost {
            self.writer.write_all(LOST_LINES)?;
        }
        self.writer.write_all(line)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::logging::test_support::FaultyWriter;

    #[test]
    fn the_first_line_after_a_failure_says_lines_were_lost() {
        let writer = FaultyWriter::default();
        let mut outlet = Outlet::new(writer.clone());
        outlet.say(b"one\n");
        writer.break_it();
        outlet.say(b"two\n");
        outlet.say(b"three\n");
        writer.mend_it();
        outlet.say(b"four\n");
        outlet.say(b"five\n");
        let lost = String::from_utf8_lossy(LOST_LINES);
        assert_eq!(writer.text(), format!("one\n{lost}four\nfive\n"));
    }

    #[test]
    fn a_failed_flush_counts_as_lost_lines() {
        let writer = FaultyWriter::default();
        let mut outlet = Outlet::new(writer.clone());
        writer.break_it();
        outlet.flush();
        writer.mend_it();
        outlet.say(b"after\n");
        let lost = String::from_utf8_lossy(LOST_LINES);
        assert_eq!(writer.text(), format!("{lost}after\n"));
    }
}
