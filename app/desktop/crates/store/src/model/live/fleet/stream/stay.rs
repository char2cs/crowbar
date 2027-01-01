use tokio::sync::watch;

#[derive(Debug)]
pub(crate) struct Stay {
    pub(super) is_here: watch::Receiver<bool>,
}

impl Stay {
    pub(crate) fn is_over(&self) -> bool {
        let has_changed = self.is_here.has_changed().unwrap_or_default();
        has_changed || !*self.is_here.borrow()
    }

    pub(crate) async fn returned(&mut self) {
        let here = self.is_here.wait_for(|is_here| *is_here).await.is_ok();
        if !here {
            std::future::pending::<()>().await;
        }
    }

    pub(crate) async fn left_and_returned(&mut self) {
        if self.is_here.changed().await.is_err() {
            return std::future::pending().await;
        }
        self.returned().await;
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn a_stay_that_is_never_left_is_waited_for_without_end() {
        let (sender, is_here) = watch::channel(true);
        let mut stay = Stay { is_here };
        assert!(!stay.is_over());
        drop(sender);
        let returned = stay.left_and_returned();
        let waited = tokio::time::timeout(std::time::Duration::ZERO, returned).await;
        assert!(waited.is_err(), "nobody came back");
    }
}
