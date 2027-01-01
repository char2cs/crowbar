mod held;
mod reach;

use std::sync::{Mutex, MutexGuard, PoisonError};

use async_channel::Receiver;
use terminal::ClientMessage;

use crate::daemon::stream::unsaid::held::{Held, is_typed};
use crate::daemon::stream::unsaid::reach::Reach;

#[derive(Debug, Default)]
pub(crate) struct Unsaid {
    held: Mutex<Held>,
}

impl Unsaid {
    fn held(&self) -> MutexGuard<'_, Held> {
        self.held.lock().unwrap_or_else(PoisonError::into_inner)
    }

    pub(crate) fn woken_by(
        &self,
        message: ClientMessage,
    ) -> bool {
        let is_key = is_typed(&message);
        if !is_key {
            self.held().keep(message);
        }
        is_key
    }

    pub(crate) async fn wait_for_more(
        &self,
        queue: &Receiver<ClientMessage>,
    ) -> bool {
        let message = queue.recv().await;
        let is_open = message.is_ok();
        if let Ok(message) = message {
            self.held().keep(message);
        }
        is_open
    }

    pub(crate) fn gather(
        &self,
        queue: &Receiver<ClientMessage>,
    ) {
        let mut held = self.held();
        while let Ok(message) = queue.try_recv() {
            held.keep(message);
        }
    }

    pub(crate) fn next(&self) -> Option<ClientMessage> {
        let held = self.held();
        held.messages.get(held.sent).cloned()
    }

    pub(crate) fn sent(&self) {
        let mut held = self.held();
        held.sent += 1;
        held.forget_what_arrived();
    }

    pub(crate) fn heard(&self) {
        let mut held = self.held();
        held.reach = Reach::Heard;
        held.forget_what_arrived();
    }

    pub(crate) fn ended(
        &self,
        queue: &Receiver<ClientMessage>,
    ) {
        let mut held = self.held();
        held.sent = 0;
        if held.reach == Reach::Heard {
            held.reach = Reach::Trying;
            return;
        }
        held.reach = Reach::Away;
        drop(held);
        self.gather(queue);
        self.held().only_the_last_of_each_kind();
    }
}

#[cfg(test)]
mod tests {
    use terminal::ClientMessage;

    use crate::daemon::rest::Binding;
    use crate::terminal_sessions::Report;
    use crate::test_support::{
        Served, View, daemon, greet, heard, memory_dial, sessions, standing, taken,
    };

    const SIZE: ClientMessage = ClientMessage::Resize {
        columns: 40,
        rows: 20,
    };

    fn typed(text: &str) -> ClientMessage {
        ClientMessage::Input(text.into())
    }

    fn say(
        view: &View,
        messages: [ClientMessage; 2],
    ) {
        let told = messages.map(|message| view.messages.try_send(message));
        assert!(told.iter().all(Result::is_ok), "the view is open");
    }

    async fn hear_it_reattach(view: &View) {
        while view.reports.recv().await.unwrap() != Report::Reattaching {}
    }

    const FOUR: [&str; 4] = [
        r#"{"data":"l"}"#,
        r#"{"cols":40,"rows":20,"type":"resize"}"#,
        r#"{"data":"s"}"#,
        r#"{"data":"\r"}"#,
    ];

    async fn four_heard(socket: &mut Served) -> Vec<String> {
        let mut all = Vec::new();
        while all.len() < FOUR.len() {
            all.push(heard(socket).await);
        }
        all
    }

    #[tokio::test(start_paused = true)]
    async fn what_is_typed_in_a_short_loss_is_sent_in_its_order() {
        let (dial, mut accepted) = memory_dial();
        let view = View::open(&sessions(&daemon(), dial), Binding::Create);
        drop(standing(&mut accepted).await);
        say(&view, [typed("l"), SIZE]);
        hear_it_reattach(&view).await;
        say(&view, [typed("s"), typed("\r")]);
        let mut back = standing(&mut accepted).await;
        assert_eq!(four_heard(&mut back).await, FOUR);
    }

    #[tokio::test(start_paused = true)]
    async fn after_a_failed_attempt_keys_are_forgotten_until_the_terminal_is_back() {
        let (dial, mut accepted) = memory_dial();
        let view = View::open(&sessions(&daemon(), dial), Binding::Create);
        drop(standing(&mut accepted).await);
        view.frames.recv().await.unwrap();
        say(&view, [typed("blind"), SIZE]);
        hear_it_reattach(&view).await;
        let mut refused = taken(&mut accepted).await;
        refused.close(None).await.unwrap();
        say(&view, [typed("still"), typed("blind")]);
        hear_it_reattach(&view).await;
        let mut back = taken(&mut accepted).await;
        assert_eq!(heard(&mut back).await, SIZE.to_json(), "it is not lost");
        say(&view, [typed("not"), typed("yet")]);
        tokio::task::yield_now().await;
        greet(&mut back).await;
        view.frames.recv().await.unwrap();
        say(&view, [typed("new"), SIZE]);
        assert_eq!(heard(&mut back).await, typed("new").to_json());
    }
}
