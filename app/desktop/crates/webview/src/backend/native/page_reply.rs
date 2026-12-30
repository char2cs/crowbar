use std::borrow::Cow;

use wry::http::Response;

pub(crate) const HTTP_INTERNAL_ERROR: u16 = 500;

type Answer = Response<Cow<'static, [u8]>>;
type Reply = Box<dyn FnOnce(Answer) + Send>;

pub(crate) fn plain_response(status: u16) -> Answer {
    Response::builder()
        .status(status)
        .body(Cow::Borrowed(&[][..]))
        .unwrap_or_default()
}

pub(crate) struct PageReply(Option<Reply>);

impl PageReply {
    pub(crate) fn new(reply: impl FnOnce(Answer) + Send + 'static) -> Self {
        Self(Some(Box::new(reply)))
    }

    pub(crate) fn send(
        mut self,
        answer: Answer,
    ) {
        self.deliver(answer);
    }

    fn deliver(
        &mut self,
        answer: Answer,
    ) {
        if let Some(reply) = self.0.take() {
            on_ui_thread(move || reply(answer));
        }
    }
}

impl Drop for PageReply {
    fn drop(&mut self) {
        if self.0.is_some() {
            self.deliver(plain_response(HTTP_INTERNAL_ERROR));
        }
    }
}

#[cfg(any(target_os = "macos", target_os = "ios"))]
use platform::on_main_thread as on_ui_thread;

#[cfg(not(any(target_os = "macos", target_os = "ios")))]
fn on_ui_thread(job: impl FnOnce()) {
    job();
}

#[cfg(test)]
mod tests {
    use std::sync::mpsc;

    use super::*;

    fn heard() -> (PageReply, mpsc::Receiver<u16>) {
        let (sink, answers) = mpsc::channel();
        let reply = PageReply::new(move |answer| {
            sink.send(answer.status().as_u16()).unwrap_or_default();
        });
        (reply, answers)
    }

    #[cfg(any(target_os = "macos", target_os = "ios"))]
    #[test]
    fn an_answer_from_another_thread_is_never_made_on_that_thread() {
        let (reply, answers) = heard();
        reply.send(plain_response(200));
        assert_eq!(answers.try_recv(), Err(mpsc::TryRecvError::Empty), "queued");
    }

    #[cfg(not(any(target_os = "macos", target_os = "ios")))]
    #[test]
    fn a_request_dropped_unanswered_is_answered_with_an_error() {
        let (reply, answers) = heard();
        drop(reply);
        assert_eq!(answers.try_recv(), Ok(HTTP_INTERNAL_ERROR), "answered");
    }
}
