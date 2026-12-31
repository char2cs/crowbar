use tokio::sync::watch;

use crate::model::live::fleet::stream::stay::Stay;

#[derive(Debug, Clone)]
pub struct Presence {
    is_here: watch::Sender<bool>,
}

impl Default for Presence {
    fn default() -> Self {
        Self {
            is_here: watch::Sender::new(true),
        }
    }
}

impl Presence {
    pub fn leave(&self) {
        self.is_here.send_replace(false);
    }

    pub fn come_back(&self) {
        self.is_here.send_replace(true);
    }

    pub(crate) fn watch(&self) -> Stay {
        Stay {
            is_here: self.is_here.subscribe(),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[tokio::test]
    async fn a_stay_is_over_once_the_app_left_and_even_when_it_is_back() {
        let presence = Presence::default();
        let mut stay = presence.watch();
        assert!(!stay.is_over());
        presence.leave();
        assert!(stay.is_over() && presence.watch().is_over());
        presence.come_back();
        assert!(stay.is_over() && !presence.watch().is_over());
        stay.returned().await;
    }
}
