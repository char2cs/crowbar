use crate::error::Result;
use crate::hosted_page::view::PageEvent;
use crate::hosted_page::view::PageHandler;

pub(crate) fn report_failed_create(
    on_page: Option<PageHandler>,
    created: Result<()>,
) {
    let Err(error) = created else {
        return;
    };
    tracing::warn!(%error, "web view creation failed");
    if let Some(on_page) = on_page {
        on_page(PageEvent::Failed(error.to_string()));
    }
}

#[cfg(test)]
mod tests {
    use std::sync::{Arc, mpsc};

    use super::*;
    use crate::error::Error;

    fn heard_when(created: Result<()>) -> Vec<PageEvent> {
        let (sink, heard) = mpsc::channel();
        let handler: PageHandler = Arc::new(move |event| sink.send(event).is_ok());
        report_failed_create(Some(handler), created);
        heard.try_iter().collect()
    }

    #[test]
    fn only_a_failed_creation_is_reported_and_only_to_a_handler() {
        let reported = vec![PageEvent::Failed("platform thread has stopped".into())];
        assert_eq!(heard_when(Ok(())), []);
        assert_eq!(heard_when(Err(Error::HostStopped)), reported);
        report_failed_create(None, Err(Error::HostStopped));
    }
}
