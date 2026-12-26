use crate::model::live::fleet::{Fleet, StreamControl};

impl Fleet {
    pub(crate) fn steer(
        &self,
        host: Option<&str>,
        control: StreamControl,
    ) {
        self.held()
            .iter()
            .filter(|(id, _)| host.is_none_or(|wanted| wanted == id.as_str()))
            .for_each(|(id, member)| member.tell(id, control));
    }

    pub(crate) fn redial(
        &self,
        host: &str,
    ) {
        if let Some(member) = self.held().get(host) {
            member.redial.notify_one();
        }
    }

    pub(crate) fn stop_all(&self) {
        self.held().values().for_each(|member| member.task.abort());
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;
    use std::time::Duration;

    use tokio::sync::{Notify, mpsc, oneshot};

    use super::*;
    use crate::model::live::fleet::stream::member::Member;
    use crate::model::live::fleet::tests::fleet;

    struct Host {
        inbox: mpsc::UnboundedReceiver<StreamControl>,
        redial: Arc<Notify>,
        stopped: oneshot::Receiver<()>,
    }

    fn follow(
        fleet: &Fleet,
        id: &str,
    ) -> Host {
        let (control, inbox) = mpsc::unbounded_channel();
        let (alive, stopped) = oneshot::channel::<()>();
        let redial = Arc::new(Notify::new());
        let task = tokio::spawn(async move {
            let _alive = alive;
            std::future::pending::<()>().await;
        });
        let member = Member {
            control,
            task,
            redial: Arc::clone(&redial),
        };
        fleet.held().insert(id.to_owned(), member);
        Host {
            inbox,
            redial,
            stopped,
        }
    }

    async fn woken(redial: Arc<Notify>) {
        redial.notified().await;
    }

    #[tokio::test]
    async fn a_control_reaches_the_named_host_or_all_of_them() {
        let (fleet, _hub) = fleet();
        let mut lab = follow(&fleet, "lab");
        let mut box_host = follow(&fleet, "box");
        fleet.steer(Some("lab"), StreamControl::Resubscribe);
        assert_eq!(lab.inbox.try_recv(), Ok(StreamControl::Resubscribe));
        assert!(box_host.inbox.try_recv().is_err());
        fleet.steer(None, StreamControl::FollowScopes);
        assert_eq!(lab.inbox.try_recv(), Ok(StreamControl::FollowScopes));
        assert_eq!(box_host.inbox.try_recv(), Ok(StreamControl::FollowScopes));
    }

    #[tokio::test]
    async fn a_redial_wakes_the_named_host_only_even_later_and_stopping_ends_every_stream() {
        let (fleet, _hub) = fleet();
        let lab = follow(&fleet, "lab");
        let box_host = follow(&fleet, "box");
        let waiting = tokio::spawn(woken(lab.redial));
        tokio::task::yield_now().await;
        fleet.redial("box");
        fleet.redial("lab");
        waiting.await.unwrap();
        fleet.stop_all();
        tokio::time::timeout(Duration::ZERO, box_host.redial.notified())
            .await
            .expect("a wake sent while the host was being dialled is kept");
        assert!(box_host.stopped.await.is_err());
    }
}
