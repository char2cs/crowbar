use crate::error::Result;
use crate::view::Id;

pub trait ViewProbe {
    fn ask(
        &self,
        _id: Id,
        _script: &str,
        _reply: Box<dyn Fn(String) + Send>,
    ) -> Result<()> {
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use std::sync::mpsc;

    use super::*;

    struct Mute;

    impl ViewProbe for Mute {}

    #[test]
    fn a_backend_that_cannot_ask_never_answers() {
        let (sink, answers) = mpsc::channel::<String>();
        let reply = Box::new(move |text| sink.send(text).unwrap_or_default());
        assert!(Mute.ask(Id(1), "1", reply).is_ok(), "accepted");
        assert_eq!(answers.try_recv(), Err(mpsc::TryRecvError::Disconnected));
    }
}
