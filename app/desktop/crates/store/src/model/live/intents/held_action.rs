use daemonapi::Call;

#[derive(Debug, Clone, PartialEq)]
pub(crate) struct HeldAction {
    pub(crate) id: String,
    pub(crate) extension: String,
    pub(crate) space: String,
    pub(crate) row: Option<String>,
    pub(crate) label: String,
    pub(crate) call: Call,
    pub(crate) failure: Option<String>,
    pub(crate) keeps_refusal: bool,
}

impl HeldAction {
    pub(crate) fn replaces(
        &self,
        earlier: &Self,
    ) -> bool {
        let same_spot = self.row == earlier.row && self.space == earlier.space;
        earlier.failure.is_some() && same_spot
    }

    pub(crate) fn is_dismissed_by(
        &self,
        id: &str,
    ) -> bool {
        let named = self.id == id || self.row.as_deref() == Some(id);
        self.failure.is_some() && named
    }

    pub(crate) fn keeps(
        &mut self,
        reason: &str,
    ) -> bool {
        if self.keeps_refusal {
            self.failure = Some(reason.to_owned());
        }
        self.keeps_refusal
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn held(
        row: Option<&str>,
        failure: Option<&str>,
    ) -> HeldAction {
        HeldAction {
            id: "a".into(),
            extension: "git".into(),
            space: "p".into(),
            row: row.map(str::to_owned),
            label: "Sync".into(),
            call: Call::post("/v1/ext/git/action"),
            failure: failure.map(str::to_owned),
            keeps_refusal: true,
        }
    }

    #[test]
    fn a_later_run_replaces_only_a_failure_at_its_own_spot() {
        let cases = [
            (held(Some("f"), Some("no")), true),
            (held(Some("f"), None), false),
            (held(Some("g"), Some("no")), false),
            (held(None, Some("no")), false),
        ];
        for (earlier, replaced) in cases {
            let later = held(Some("f"), None);
            assert_eq!(later.replaces(&earlier), replaced, "{earlier:?}");
        }
    }

    #[test]
    fn only_a_failed_action_is_dismissed_by_its_row_or_its_id() {
        let cases = [
            ("f", Some("no"), true),
            ("a", Some("no"), true),
            ("g", Some("no"), false),
            ("f", None, false),
        ];
        for (id, failure, dismissed) in cases {
            let held = held(Some("f"), failure);
            assert_eq!(held.is_dismissed_by(id), dismissed, "{id} {failure:?}");
        }
    }

    fn refused(mut action: HeldAction) -> (bool, bool) {
        (action.keeps("no"), action.failure.is_some())
    }

    #[test]
    fn a_refusal_is_kept_only_where_it_can_be_shown() {
        let shown = held(Some("f"), None);
        let hidden = HeldAction {
            keeps_refusal: false,
            ..shown.clone()
        };
        assert_eq!([shown, hidden].map(refused), [(true, true), (false, false)]);
    }
}
