use tokio::sync::oneshot;

#[derive(Debug)]
#[must_use = "a pairing that nobody accepts is undone"]
pub struct Joined {
    pub(super) client_id: String,
    pub(super) accepted: oneshot::Sender<()>,
}

impl Joined {
    pub fn accept(self) -> String {
        match self.accepted.send(()) {
            Ok(()) | Err(()) => self.client_id,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn joined() -> (Joined, oneshot::Receiver<()>) {
        let (accepted, heard) = oneshot::channel();
        let client_id = "c1".to_owned();
        let joined = Joined {
            client_id,
            accepted,
        };
        (joined, heard)
    }

    #[tokio::test]
    async fn only_what_is_accepted_is_told_as_accepted() {
        let (kept, heard) = joined();
        assert_eq!(kept.accept(), "c1");
        assert!(heard.await.is_ok());
        let (left, heard) = joined();
        drop(left);
        assert!(heard.await.is_err());
    }
}
