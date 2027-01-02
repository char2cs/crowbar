use crate::page::state::page_update::PageUpdate;

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub struct PageState {
    url: String,
    title: Option<String>,
    loading: bool,
    failure: Option<String>,
}

impl PageState {
    pub fn apply(
        &mut self,
        update: PageUpdate,
    ) {
        match update {
            PageUpdate::Loading { url } => {
                self.url = url;
                self.title = None;
                self.loading = true;
                self.failure = None;
            },
            PageUpdate::Loaded { url } => {
                self.url = url;
                self.loading = false;
                self.failure = None;
            },
            PageUpdate::Unreached { reason } => {
                self.loading = false;
                self.failure = Some(reason);
            },
            PageUpdate::Moved { url } => self.url = url,
            PageUpdate::Title { title } => self.title = Some(title),
            PageUpdate::Picked { .. }
            | PageUpdate::PickEnded
            | PageUpdate::PickFailed { .. }
            | PageUpdate::AgentReply { .. } => {},
        }
    }

    #[must_use]
    pub fn url(&self) -> &str {
        &self.url
    }

    #[must_use]
    pub fn is_loading(&self) -> bool {
        self.loading
    }

    #[must_use]
    pub fn failure(&self) -> Option<&str> {
        self.failure.as_deref()
    }

    #[must_use]
    pub fn title(&self) -> Option<&str> {
        self.title.as_deref()
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_navigation_runs_from_loading_to_loaded_and_forgets_the_old_title() {
        let mut state = PageState::default();
        state.apply(PageUpdate::title("Old"));
        state.apply(PageUpdate::Loading {
            url: "https://a.test/x".into(),
        });
        assert_eq!((state.is_loading(), state.title()), (true, None));
        state.apply(PageUpdate::title("A page"));
        state.apply(PageUpdate::Loaded {
            url: "https://a.test/x".into(),
        });
        assert_eq!(
            (state.url(), state.is_loading(), state.title()),
            ("https://a.test/x", false, Some("A page"))
        );
    }

    #[test]
    fn a_page_that_was_not_reached_says_why_until_it_is_tried_again() {
        let loading = || PageUpdate::Loading {
            url: "https://a.test/".into(),
        };
        let mut state = PageState::default();
        state.apply(loading());
        state.apply(PageUpdate::unreached("The request timed out."));
        let why = Some("The request timed out.");
        assert_eq!((state.is_loading(), state.failure()), (false, why));
        assert_eq!(state.url(), "https://a.test/", "what to try again");
        state.apply(loading());
        assert_eq!((state.is_loading(), state.failure()), (true, None));
    }
}
