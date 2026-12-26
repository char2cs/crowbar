use webview::{ProtocolResponder, ProtocolResponse};

use crate::scheme::guard::status;

pub(crate) struct ReadAnswer(pub(crate) Option<ProtocolResponder>);

impl ReadAnswer {
    pub(crate) fn send(
        &mut self,
        response: ProtocolResponse,
    ) {
        if let Some(respond) = self.0.take() {
            respond(response);
        }
    }
}

impl Drop for ReadAnswer {
    fn drop(&mut self) {
        self.send(status::error(status::INTERNAL_ERROR, "the read never ran"));
    }
}

#[cfg(test)]
mod tests {
    use std::sync::mpsc;

    use super::*;

    #[test]
    fn a_read_that_never_runs_still_answers() {
        let (sender, receiver) = mpsc::channel();
        drop(ReadAnswer(Some(Box::new(move |response| {
            sender.send(response).unwrap();
        }))));
        assert_eq!(
            receiver.recv().unwrap().status,
            status::INTERNAL_ERROR,
            "answered"
        );
    }
}
