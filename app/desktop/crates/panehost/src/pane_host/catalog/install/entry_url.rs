use protocol::{HostId, PaneOrigin, PaneTypeId};

use crate::pane_host::catalog::registry::pane_type::PaneType;

pub(crate) fn entry_url(
    scheme: &str,
    host: &HostId,
    pane_type: &PaneType,
) -> String {
    let entry = pane_type.entry.trim_start_matches('/');
    match owner_segment(&pane_type.id) {
        Some(extension) => format!("{scheme}://{host}/panes/ext/{extension}/{entry}"),
        None => format!("{scheme}://{host}/panes/core/{entry}"),
    }
}

fn owner_segment(id: &PaneTypeId) -> Option<String> {
    match id.origin() {
        PaneOrigin::Core => None,
        PaneOrigin::Extension(extension) => Some(extension.to_string()),
    }
}

const GENERATION_PARAM: &str = "g";

fn with_generation(
    page: &str,
    generation: u64,
) -> String {
    if page.contains('?') {
        return format!("{page}&{GENERATION_PARAM}={generation}");
    }
    format!("{page}?{GENERATION_PARAM}={generation}")
}

pub(crate) fn tagged(
    url: &str,
    generation: u64,
) -> String {
    let (page, fragment) = url.split_once('#').unwrap_or((url, ""));
    let tagged = with_generation(page, generation);
    if fragment.is_empty() {
        return tagged;
    }
    format!("{tagged}#{fragment}")
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::pane_host::catalog::registry::pane_type::Multiplicity;
    use crate::pane_host::catalog::registry::pane_type::PaneLifecycle;

    fn pane_type(
        id: &str,
        entry: &str,
    ) -> PaneType {
        PaneType {
            id: PaneTypeId::new(id).unwrap(),
            title: String::new(),
            entry: entry.into(),
            kind: crate::pane_host::catalog::registry::pane_type::PaneKind::Web,
            lifecycle: PaneLifecycle::Parkable,
            multiplicity: Multiplicity::Single,
            surface: None,
        }
    }

    #[test]
    fn core_and_extension_entries_live_under_their_own_prefix() {
        let host = HostId::new("local").unwrap();
        assert_eq!(
            entry_url("crowbar", &host, &pane_type("core.chat", "chat/index.html")),
            "crowbar://local/panes/core/chat/index.html",
            "core"
        );
        assert_eq!(
            entry_url(
                "crowbar",
                &host,
                &pane_type("ext.git.review", "/ui/review.html")
            ),
            "crowbar://local/panes/ext/git/ui/review.html",
            "extension"
        );
    }

    #[test]
    fn urls_are_tagged_with_the_page_generation() {
        assert_eq!(
            tagged("crowbar://local/panes/core/x.html", 4),
            "crowbar://local/panes/core/x.html?g=4",
            "plain"
        );
        assert_eq!(
            tagged("crowbar://local/x.html?a=1", 4),
            "crowbar://local/x.html?a=1&g=4",
            "with a query"
        );
        assert_eq!(
            tagged("crowbar://local/panes/ext/git/ui/index.html#review", 4),
            "crowbar://local/panes/ext/git/ui/index.html?g=4#review",
            "with a fragment"
        );
    }
}
