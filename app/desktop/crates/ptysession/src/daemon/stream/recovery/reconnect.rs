use std::time::Duration;

use async_channel::Receiver;
use terminal::ClientMessage;

const MAX_ATTEMPTS: u32 = 8;
const FIRST_DELAY: Duration = Duration::from_millis(500);
const LONGEST_DELAY: Duration = Duration::from_secs(8);

#[derive(Debug, Default)]
pub(crate) struct Reconnect {
    failures: u32,
    has_lost: bool,
}

impl Reconnect {
    pub(crate) fn connected(&mut self) {
        self.failures = 0;
    }

    pub(crate) fn lost(&mut self) {
        self.connected();
        self.has_lost = true;
    }

    pub(crate) fn still_to_say(
        &self,
        waiting: &Receiver<ClientMessage>,
    ) -> Vec<ClientMessage> {
        if !self.has_lost {
            return Vec::new();
        }
        let waiting = std::iter::from_fn(|| waiting.try_recv().ok());
        let is_typed = |message: &ClientMessage| matches!(message, ClientMessage::Input(_));
        waiting.filter(|message| !is_typed(message)).collect()
    }

    pub(crate) fn next_delay(&mut self) -> Option<Duration> {
        if self.failures >= MAX_ATTEMPTS {
            return None;
        }
        let delay = FIRST_DELAY
            .saturating_mul(2u32.saturating_pow(self.failures))
            .min(LONGEST_DELAY);
        self.failures += 1;
        Some(delay)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::daemon::rest::Binding;
    use crate::terminal_sessions::Report;
    use crate::test_support::{View, daemon, first_heard, memory_dial, sessions};

    const CASES: [u64; 8] = [500, 1000, 2000, 4000, 8000, 8000, 8000, 8000];

    #[test]
    fn delays_double_up_to_a_cap_then_give_up() {
        let mut reconnect = Reconnect::default();
        for (attempt, millis) in CASES.iter().enumerate() {
            let delay = reconnect.next_delay();
            assert_eq!(delay, Some(Duration::from_millis(*millis)), "{attempt}");
        }
        assert_eq!(reconnect.next_delay(), None);
    }

    #[test]
    fn a_connection_starts_the_count_over() {
        let mut reconnect = Reconnect::default();
        reconnect.next_delay();
        reconnect.next_delay();
        reconnect.connected();
        assert_eq!(reconnect.next_delay(), Some(FIRST_DELAY));
    }
    async fn hear(
        view: &View,
        report: Report,
    ) {
        while view.reports.recv().await.unwrap() != report {}
    }

    fn say(
        view: &View,
        text: &str,
    ) {
        let typed = ClientMessage::Input(text.into());
        view.messages.try_send(typed).unwrap();
    }

    #[tokio::test(start_paused = true)]
    async fn what_was_typed_blind_is_not_run_when_the_stream_is_back() {
        let (dial, mut accepted) = memory_dial();
        let view = View::open(&sessions(&daemon(), dial), Binding::Create);
        say(&view, "early");
        assert!(first_heard(&mut accepted).await.contains("early"));
        say(&view, "blind");
        hear(&view, Report::Reattaching).await;
        say(&view, "blind too");
        let size = ClientMessage::Resize {
            columns: 40,
            rows: 20,
        };
        view.messages.try_send(size.clone()).unwrap();
        assert_eq!(first_heard(&mut accepted).await, size.to_json());
    }
}
