type Stop = Box<dyn FnOnce() + Send>;

#[must_use = "a fetch ends when this is let go"]
pub struct Fetching(Option<Stop>);

impl Fetching {
    pub fn stopped_by(stop: impl FnOnce() + Send + 'static) -> Self {
        Self(Some(Box::new(stop)))
    }
}

impl Drop for Fetching {
    fn drop(&mut self) {
        if let Some(stop) = self.0.take() {
            stop();
        }
    }
}

impl std::fmt::Debug for Fetching {
    fn fmt(
        &self,
        f: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        f.debug_struct("Fetching").finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use std::sync::mpsc::channel;

    use super::*;

    #[test]
    fn a_fetch_is_stopped_once_when_it_is_let_go() {
        let (told, heard) = channel();
        let fetching = Fetching::stopped_by(move || told.send(()).unwrap());
        assert!(heard.try_recv().is_err(), "it goes on");
        drop(fetching);
        assert!(heard.try_recv().is_ok());
    }
}
