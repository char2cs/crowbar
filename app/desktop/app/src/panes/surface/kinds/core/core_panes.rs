use protocol::{PaneTypeId, Params};

use crate::error::Result;

pub(crate) const CHAT: &str = PaneTypeId::CHAT;
pub(crate) const AWAITING: &str = "awaiting";
pub(crate) const BROWSER: &str = browser::BROWSER_PANE_TYPE;

pub(crate) fn awaiting_first_message(params: Params) -> Result<Params> {
    Ok(params.with(AWAITING, "first-message")?)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_thread_that_waits_for_its_first_message_says_so() {
        let params = awaiting_first_message(Params::default()).unwrap();
        assert_eq!(params.get(AWAITING), Some("first-message"));
    }
}
