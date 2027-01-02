use tokio::sync::{Notify, mpsc};

use crate::model::live::fleet::stream::stream_control::StreamControl;

pub(crate) enum Step {
    Frame(Option<String>),
    Control(Option<StreamControl>),
    Owing,
}

pub(crate) async fn next_step(
    incoming: &mut mpsc::Receiver<String>,
    controls: &mut mpsc::UnboundedReceiver<StreamControl>,
    owing: &Notify,
) -> Step {
    tokio::select! {
        text = incoming.recv() => Step::Frame(text),
        control = controls.recv() => Step::Control(control),
        () = owing.notified() => Step::Owing,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn a_frame_a_control_and_an_owed_list_each_wake_the_session_as_their_own_step() {
        let (frames, mut incoming) = mpsc::channel(1);
        let (controls, mut inbox) = mpsc::unbounded_channel();
        let owing = Notify::new();
        frames.send("text".to_owned()).await.unwrap();
        assert!(matches!(
            next_step(&mut incoming, &mut inbox, &owing).await,
            Step::Frame(Some(text)) if text == "text"
        ));
        controls.send(StreamControl::Resubscribe).unwrap();
        assert!(matches!(
            next_step(&mut incoming, &mut inbox, &owing).await,
            Step::Control(Some(_))
        ));
        owing.notify_one();
        let step = next_step(&mut incoming, &mut inbox, &owing).await;
        assert!(matches!(step, Step::Owing));
    }
}
