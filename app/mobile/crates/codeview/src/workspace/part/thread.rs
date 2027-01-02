use panehost::chat_params;
use protocol::{PaneTypeId, Params};

const SAID_EMPTY: &str = "empty";

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Thread {
    pub id: String,
    pub title: String,
    pub route: String,
    pub space: String,
    pub host: String,
    pub page: Option<(PaneTypeId, Params)>,
    pub empty: Option<bool>,
}

impl Thread {
    pub(crate) fn params_to_show(
        &self,
        kept: Option<&Params>,
    ) -> panehost::Result<Params> {
        let kept = kept.filter(|kept| self.empty.is_some() || kept.get(SAID_EMPTY).is_none());
        let params = kept.cloned().map_or_else(|| chat_params(&self.id), Ok)?;
        match self.empty {
            Some(empty) => Ok(params.with(SAID_EMPTY, empty.to_string())?),
            None => Ok(params),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::screen::thread;

    #[test]
    fn what_was_said_of_an_emptiness_is_not_kept_once_it_is_unknown() {
        let kept = chat_params("t1").unwrap().with("folderId", "f").unwrap();
        let said = kept.clone().with(SAID_EMPTY, "true").unwrap();
        let cases = [
            (None, Some(&kept), Some("f"), None),
            (None, Some(&said), None, None),
            (Some(false), Some(&said), Some("f"), Some("false")),
            (Some(true), None, None, Some("true")),
        ];
        let mut shown = thread("t1");
        for (empty, before, folder, told) in cases {
            shown.empty = empty;
            let params = shown.params_to_show(before).unwrap();
            let heard = (params.get("folderId"), params.get(SAID_EMPTY));
            assert_eq!(heard, (folder, told), "{empty:?} {before:?}");
        }
    }
}
