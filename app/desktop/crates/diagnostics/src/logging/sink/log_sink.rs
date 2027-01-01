use std::sync::{Arc, Mutex, MutexGuard, PoisonError};

use crate::logging::sink::outlet::Outlet;

#[derive(Clone)]
pub(crate) struct LogSink {
    outlets: Arc<Mutex<[Outlet; 2]>>,
}

impl LogSink {
    pub(crate) fn new(outlets: [Outlet; 2]) -> Self {
        Self {
            outlets: Arc::new(Mutex::new(outlets)),
        }
    }

    pub(crate) fn say(
        &self,
        line: &[u8],
    ) {
        self.outlets()
            .iter_mut()
            .for_each(|outlet| outlet.say(line));
    }

    pub(crate) fn flush(&self) {
        self.outlets().iter_mut().for_each(Outlet::flush);
    }

    fn outlets(&self) -> MutexGuard<'_, [Outlet; 2]> {
        self.outlets.lock().unwrap_or_else(PoisonError::into_inner)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::logging::test_support::FaultyWriter;

    #[test]
    fn clones_say_into_the_same_outlets() {
        let (file, echo) = (FaultyWriter::default(), FaultyWriter::default());
        let sink = LogSink::new([Outlet::new(file.clone()), Outlet::new(echo.clone())]);
        sink.clone().say(b"from the clone\n");
        assert_eq!(file.text(), "from the clone\n");
        assert_eq!(echo.text(), "from the clone\n");
    }
}
