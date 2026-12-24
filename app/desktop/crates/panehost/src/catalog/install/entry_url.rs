use std::fmt::Display;

use protocol::{HostId, PaneOrigin, PaneTypeId};

use crate::catalog::registry::pane_type::PaneType;

const BUNDLE_DIR: &str = "ui/";

pub(crate) fn entry_url(
    scheme: &str,
    host: &HostId,
    pane_type: &PaneType,
) -> String {
    let entry = pane_type.entry.trim_start_matches('/');
    match owner_segment(&pane_type.id) {
        Some(extension) => {
            let page = entry.strip_prefix(BUNDLE_DIR).unwrap_or(entry);
            format!("{scheme}://{host}/panes/ext/{extension}/{page}")
        },
        None => format!("{scheme}://{host}/panes/core/{entry}"),
    }
}

fn owner_segment(id: &PaneTypeId) -> Option<String> {
    match id.origin() {
        PaneOrigin::Core => None,
        PaneOrigin::Extension(extension) => Some(extension.to_string()),
    }
}

const TYPE_PARAM: &str = "t";

const GENERATION_PARAM: &str = "g";

fn with_param(
    page: &str,
    name: &str,
    value: impl Display,
) -> String {
    if page.contains('?') {
        return format!("{page}&{name}={value}");
    }
    format!("{page}?{name}={value}")
}

pub(crate) fn tagged(
    url: &str,
    pane_type: &PaneTypeId,
    generation: u64,
) -> String {
    let (page, fragment) = url.split_once('#').unwrap_or((url, ""));
    let typed = match pane_type.origin() {
        PaneOrigin::Core => page.to_owned(),
        PaneOrigin::Extension(_) => with_param(page, TYPE_PARAM, pane_type),
    };
    let tagged = with_param(&typed, GENERATION_PARAM, generation);
    if fragment.is_empty() {
        return tagged;
    }
    format!("{tagged}#{fragment}")
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::catalog::registry::pane_type::Multiplicity;
    use crate::catalog::registry::pane_type::PaneLifecycle;

    fn pane_type(
        id: &str,
        entry: &str,
    ) -> PaneType {
        PaneType {
            id: PaneTypeId::new(id).unwrap(),
            title: String::new(),
            entry: entry.into(),
            kind: crate::catalog::registry::pane_type::PaneKind::Web,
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
            "crowbar://local/panes/ext/git/review.html",
            "extension, whose folder the engine already serves as ui/"
        );
        assert_eq!(
            entry_url(
                "crowbar",
                &host,
                &pane_type("ext.git.discard", "ui/index.html#discard")
            ),
            "crowbar://local/panes/ext/git/index.html#discard",
            "as the manifest writes it"
        );
    }

    type Case = (&'static str, &'static str, &'static str, &'static str);

    const TAGGED: [Case; 5] = [
        (
            "plain",
            "core.x",
            "crowbar://local/panes/core/x.html",
            "crowbar://local/panes/core/x.html?g=4",
        ),
        (
            "with a query",
            "core.x",
            "crowbar://local/x.html?a=1",
            "crowbar://local/x.html?a=1&g=4",
        ),
        (
            "with a fragment",
            "core.x",
            "crowbar://local/panes/core/x.html#review",
            "crowbar://local/panes/core/x.html?g=4#review",
        ),
        (
            "extension with a fragment",
            "ext.git.discard",
            "crowbar://local/panes/ext/git/index.html#discard",
            "crowbar://local/panes/ext/git/index.html?t=ext.git.discard&g=4#discard",
        ),
        (
            "extension with a query",
            "ext.git.discard",
            "crowbar://local/x.html?a=1",
            "crowbar://local/x.html?a=1&t=ext.git.discard&g=4",
        ),
    ];

    #[test]
    fn urls_are_tagged_with_an_extension_type_and_the_page_generation() {
        for (name, type_id, url, expected) in TAGGED {
            let type_id = PaneTypeId::new(type_id).unwrap();
            assert_eq!(tagged(url, &type_id, 4), expected, "{name}");
        }
    }
}
