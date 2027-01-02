use std::io::{self, Write};

use tracing_subscriber::fmt::MakeWriter;

use crate::logging::sink::log_sink::LogSink;

pub(crate) struct SinkWriter {
    pub(crate) sink: LogSink,
}

impl Write for SinkWriter {
    fn write(
        &mut self,
        buf: &[u8],
    ) -> io::Result<usize> {
        self.sink.say(buf);
        Ok(buf.len())
    }

    fn flush(&mut self) -> io::Result<()> {
        self.sink.flush();
        Ok(())
    }
}

impl MakeWriter<'_> for LogSink {
    type Writer = SinkWriter;

    fn make_writer(&self) -> SinkWriter {
        SinkWriter { sink: self.clone() }
    }
}

#[cfg(test)]
mod tests {
    use std::path::Path;
    use std::sync::Arc;

    use super::*;
    use crate::logging::file::log_store::LogStore;
    use crate::logging::file::rotating_log::RotatingLog;
    use crate::logging::sink::outlet::Outlet;
    use crate::logging::test_support::{FaultyWriter, InMemoryLogStore};

    #[test]
    fn events_reach_the_file() {
        let store = Arc::new(InMemoryLogStore::default());
        let shared: Arc<dyn LogStore> = Arc::<InMemoryLogStore>::clone(&store);
        let path = Path::new("crowbar.log");
        let file = RotatingLog::open(shared, path, (1024, 1)).unwrap();
        let echo = FaultyWriter::default();
        let sink = LogSink::new([Outlet::new(file), Outlet::new(echo)]);
        let mut writer = sink.make_writer();
        writer.write_all(b"one event\n").unwrap();
        writer.flush().unwrap();
        assert_eq!(store.text(path).as_deref(), Some("one event\n"));
    }

    #[test]
    fn a_broken_outlet_neither_fails_the_event_nor_keeps_it_from_the_other() {
        for broken in [0, 1] {
            let writers = [FaultyWriter::default(), FaultyWriter::default()];
            writers[broken].break_it();
            let outlets = writers.clone().map(Outlet::new);
            let mut writer = LogSink::new(outlets).make_writer();
            writer.write_all(b"one event\n").unwrap();
            writer.flush().unwrap();
            assert_eq!(writers[1 - broken].text(), "one event\n");
        }
    }
}
