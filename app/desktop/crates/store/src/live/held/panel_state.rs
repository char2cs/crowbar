mod asking;
mod chat_panel;
mod expansions;
mod file_entry;
mod follower;
mod following;
mod ignore_rules;
mod rule_set;
mod statuses;

pub(crate) use chat_panel::ChatPanel;
pub(crate) use expansions::Expansions;
pub(crate) use file_entry::FileEntry;
pub use follower::Follower;
pub(crate) use following::Following;

use std::collections::{BTreeMap, BTreeSet, HashMap};

#[derive(Debug, Clone)]
pub(crate) struct PanelState {
    followers: BTreeMap<Follower, Following>,
    chats: HashMap<String, ChatPanel>,
    last: Follower,
}

impl Default for PanelState {
    fn default() -> Self {
        Self {
            followers: BTreeMap::from([(Follower::MAIN, Following::default())]),
            chats: HashMap::new(),
            last: Follower::MAIN,
        }
    }
}

impl PanelState {
    pub(crate) fn add(&mut self) -> Follower {
        self.last = self.last.after();
        self.followers.insert(self.last, Following::default());
        self.last
    }

    pub(crate) fn release(
        &mut self,
        follower: Follower,
    ) {
        if follower != Follower::MAIN {
            self.follow(follower, None);
            self.followers.remove(&follower);
        }
    }

    pub(crate) fn follow(
        &mut self,
        follower: Follower,
        chat: Option<String>,
    ) -> bool {
        let Some(following) = self.followers.get_mut(&follower) else {
            return false;
        };
        if following.chat == chat {
            return false;
        }
        following.follow(chat.clone());
        if let Some(chat) = chat {
            self.chats.entry(chat).or_default();
        }
        let followers = &self.followers;
        self.chats.retain(|chat, _| {
            followers
                .values()
                .any(|following| following.chat.as_deref() == Some(chat.as_str()))
        });
        true
    }

    pub(crate) fn followers(&self) -> Vec<Follower> {
        self.followers.keys().copied().collect()
    }

    pub(crate) fn following(
        &self,
        follower: Follower,
    ) -> Option<&Following> {
        self.followers.get(&follower)
    }

    pub(crate) fn following_mut(
        &mut self,
        follower: Follower,
    ) -> Option<&mut Following> {
        self.followers.get_mut(&follower)
    }

    pub(crate) fn chat_of(
        &self,
        follower: Follower,
    ) -> Option<&str> {
        self.following(follower)?.chat.as_deref()
    }

    pub(crate) fn followed(&self) -> BTreeSet<&str> {
        self.followers
            .values()
            .filter_map(|following| following.chat.as_deref())
            .collect()
    }

    pub(crate) fn panel(
        &self,
        follower: Follower,
    ) -> Option<&ChatPanel> {
        self.chat(self.chat_of(follower)?)
    }

    pub(crate) fn chat(
        &self,
        chat: &str,
    ) -> Option<&ChatPanel> {
        self.chats.get(chat)
    }

    pub(crate) fn chat_mut(
        &mut self,
        chat: &str,
    ) -> Option<&mut ChatPanel> {
        self.chats.get_mut(chat)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn listed(
        panels: &mut PanelState,
        chat: &str,
    ) {
        if let Some(panel) = panels.chat_mut(chat) {
            panel.list("", Vec::new());
        }
    }

    type Stamp = (Option<(u64, u64)>, Option<u64>);

    fn stamp(
        panels: &PanelState,
        follower: Follower,
    ) -> Stamp {
        let own = panels.following(follower).map(Following::version);
        (own, panels.panel(follower).map(ChatPanel::version))
    }

    fn two_followers_of_one_chat_share_its_data_and_keep_their_own_expansions() {
        let mut panels = PanelState::default();
        let window = panels.add();
        panels.follow(Follower::MAIN, Some("a".into()));
        listed(&mut panels, "a");
        panels.follow(window, Some("a".into()));
        let shared = panels.panel(window).map(|panel| panel.listings.len());
        assert_eq!(
            shared,
            Some(1),
            "the window reads the main window's listing"
        );
        if let Some(following) = panels.following_mut(window) {
            following.expansions.toggle("w", "src");
        }
        let open = |follower| {
            let following = panels.following(follower);
            following.is_some_and(|following| following.expansions.contains("w", "src"))
        };
        assert_eq!((open(Follower::MAIN), open(window)), (false, true));
    }

    fn a_chat_is_held_while_anyone_follows_it_and_forgotten_after() {
        let mut panels = PanelState::default();
        let window = panels.add();
        panels.follow(Follower::MAIN, Some("a".into()));
        panels.follow(window, Some("a".into()));
        panels.follow(Follower::MAIN, Some("b".into()));
        assert!(panels.chat("a").is_some() && panels.chat("b").is_some());
        assert_eq!(panels.followed(), BTreeSet::from(["a", "b"]));
        panels.release(window);
        assert!(panels.chat("a").is_none(), "nobody follows it any more");
        assert_eq!(panels.followed(), BTreeSet::from(["b"]));
        panels.follow(window, Some("c".into()));
        assert!(
            panels.chat("c").is_none(),
            "a released follower follows nothing"
        );
    }

    fn the_main_follower_stays_and_each_new_one_is_distinct() {
        let mut panels = PanelState::default();
        let (first, second) = (panels.add(), panels.add());
        assert!(first != second && first != Follower::MAIN);
        panels.release(Follower::MAIN);
        panels.release(first);
        panels.release(first);
        assert_eq!(panels.followers(), [Follower::MAIN, second]);
    }

    fn following_back_a_dropped_chat_starts_it_afresh_under_a_new_stamp() {
        let mut panels = PanelState::default();
        panels.follow(Follower::MAIN, Some("a".into()));
        listed(&mut panels, "a");
        let shown = stamp(&panels, Follower::MAIN);
        assert!(
            !panels.follow(Follower::MAIN, Some("a".into())),
            "unchanged"
        );
        assert_eq!(stamp(&panels, Follower::MAIN), shown);
        assert!(panels.follow(Follower::MAIN, Some("b".into())));
        panels.follow(Follower::MAIN, Some("a".into()));
        let listings = panels
            .panel(Follower::MAIN)
            .map(|panel| panel.listings.len());
        assert_eq!(listings, Some(0));
        assert_ne!(stamp(&panels, Follower::MAIN), shown);
    }

    fn a_followers_stamp_moves_for_its_chat_and_stands_for_another() {
        let mut panels = PanelState::default();
        let window = panels.add();
        panels.follow(Follower::MAIN, Some("a".into()));
        panels.follow(window, Some("b".into()));
        let before = stamp(&panels, Follower::MAIN);
        listed(&mut panels, "b");
        assert_eq!(stamp(&panels, Follower::MAIN), before, "another chat");
        listed(&mut panels, "a");
        assert_ne!(stamp(&panels, Follower::MAIN), before, "its own chat");
    }

    const CASES: [fn(); 5] = [
        two_followers_of_one_chat_share_its_data_and_keep_their_own_expansions,
        a_chat_is_held_while_anyone_follows_it_and_forgotten_after,
        the_main_follower_stays_and_each_new_one_is_distinct,
        following_back_a_dropped_chat_starts_it_afresh_under_a_new_stamp,
        a_followers_stamp_moves_for_its_chat_and_stands_for_another,
    ];

    #[test]
    fn the_panels_hold_each_followers_chat_once() {
        for case in CASES {
            case();
        }
    }
}
