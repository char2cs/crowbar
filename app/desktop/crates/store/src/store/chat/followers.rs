use crate::model::live::panel_loader;
use crate::model::live::{Follower, StreamControl};
use crate::store::Store;

impl Store {
    pub fn add_follower(&self) -> Follower {
        self.hub.edit_view(|state| state.panels.add())
    }

    pub fn release_follower(
        &self,
        follower: Follower,
    ) {
        self.hub.edit_view(|state| state.panels.release(follower));
        self.fleet.steer(None, StreamControl::FollowScopes);
    }

    pub fn follow(
        &self,
        follower: Follower,
        chat: Option<&str>,
    ) -> bool {
        let chat = chat.map(str::to_owned);
        if !self
            .hub
            .edit_view(|state| state.panels.follow(follower, chat))
        {
            return false;
        }
        self.fleet.steer(None, StreamControl::FollowScopes);
        let wiring = (&self.commands.handle, &self.commands.outcome);
        panel_loader::followed_ask::ask_for(&self.hub, follower, wiring);
        true
    }
}

#[cfg(test)]
mod tests {
    use sidebar::{CurrentChat as _, RowId};

    use super::*;
    use crate::test_support::local_store;

    #[tokio::test]
    async fn a_follower_follows_its_own_chat_until_it_is_released() {
        let data = local_store(1);
        let pip = data.add_follower();
        data.follow(pip, Some("hc"));
        let followed = [Follower::MAIN, pip].map(|follower| data.view(follower).current_chat());
        assert_eq!(followed, [None, Some(RowId::from("hc"))]);
        data.release_follower(pip);
        data.follow(pip, Some("hc"));
        assert_eq!(data.view(pip).current_chat(), None);
    }
}
