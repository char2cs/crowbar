use crate::error::Result;
use crate::hosted_page::view::Id;

pub trait ViewProbe {
    fn ask(
        &self,
        id: Id,
        script: &str,
        reply: Box<dyn Fn(String) + Send>,
    ) -> Result<()>;
}

#[cfg(test)]
mod tests {
    use std::sync::mpsc;

    use super::*;
    use crate::error::Error;

    struct Mute;

    impl ViewProbe for Mute {
        fn ask(
            &self,
            _id: Id,
            _script: &str,
            _reply: Box<dyn Fn(String) + Send>,
        ) -> Result<()> {
            Err(Error::Unsupported("asking a page"))
        }
    }

    #[test]
    fn a_backend_that_cannot_ask_says_so_instead_of_dropping_the_reply() {
        let (sink, answers) = mpsc::channel::<String>();
        let reply = Box::new(move |text| sink.send(text).unwrap_or_default());
        let refused = Mute.ask(Id(1), "1", reply);
        assert!(matches!(refused, Err(Error::Unsupported(_))), "{refused:?}");
        assert_eq!(answers.try_recv(), Err(mpsc::TryRecvError::Disconnected));
    }
}
