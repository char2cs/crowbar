use store::DraftThread;

use crate::phone::link::connection::Connection;
use crate::phone::shown::ports::composing::Composing;

impl Composing for Connection {
    fn settled(
        &self,
        draft: DraftThread,
    ) -> DraftThread {
        self.store.settled_draft(draft)
    }

    fn outside_a_gone_folder(
        &self,
        draft: &DraftThread,
    ) -> Option<DraftThread> {
        self.store.draft_outside_gone_folder(draft)
    }

    fn follow_places(
        &self,
        wanted: Option<(&str, &DraftThread)>,
    ) {
        self.store.follow_footer(wanted);
    }

    fn send_places_again(
        &self,
        pane: &str,
    ) {
        self.store.resend_footer(pane);
    }

    fn ask_places_again(
        &self,
        pane: &str,
    ) {
        self.store.retry_footer(pane);
    }

    fn extension_name(
        &self,
        space: &str,
        extension: &str,
    ) -> Option<String> {
        self.store.extension_name(space, extension)
    }
}

#[cfg(test)]
mod tests {
    use store::footer::Mode;

    use super::*;
    use crate::phone::shown::test_support::linked::started;

    #[test]
    fn where_a_host_is_not_read_a_new_thread_stays_where_it_was_asked_for() {
        let draft = DraftThread {
            id: "draft-1".to_owned(),
            space: "inv".to_owned(),
            folder: "demo".to_owned(),
            parent: String::new(),
            mode: Mode::New,
        };
        let connection = started(&["studio"]);
        assert_eq!(connection.settled(draft.clone()), draft);
        assert_eq!(connection.outside_a_gone_folder(&draft), None);
        assert_eq!(Composing::extension_name(&connection, "inv", "git"), None);
        connection.follow_places(Some(("p1", &draft)));
        connection.send_places_again("p1");
        connection.ask_places_again("p1");
    }
}
