use crate::schema::Control;
use crate::schema::ControlWidth;
use crate::schema::Need;
use crate::schema::Page;
use crate::schema::Section;
use crate::schema::catalog::rows::row;
use crate::values::Value;

pub(super) fn page() -> Page {
    Page::new("general", "General", "gear")
        .indexed(crate::schema::catalog::search_index::entries(
            crate::schema::catalog::search_index::GENERAL,
        ))
        .block(layout())
}

fn layout() -> Section {
    Section::new("Layout")
        .headerless()
        .row(row(
            ("sidebarPosition", "Sidebar Position"),
            "Which side the file sidebar appears on",
            Control::segmented(&[("left", "Left"), ("right", "Right")]),
            "left",
        ).needing(Need::Window))
        .row(row(
            ("tabListScope", "Tab list"),
            "Which tabs the strip lists: those of the current space, or every tab open on this client across all spaces and hosts",
            Control::select(
                &[("project", "Current space"), ("all", "Everything on this client")],
                ControlWidth::Default,
            ),
            "project",
        ).needing(Need::Window))
        .row(row(
            ("sidebarFollowsFocus", "Sidebar follows focus"),
            "Show Chats, Files or Git when you focus or open a chat, a file or a review.",
            Control::switch(),
            Value::Bool(true),
        ).needing(Need::Window))
        .row(row(
            ("buildReadout", "Build readout"),
            "Show the build and daemon connection at the foot of the sidebar",
            Control::switch(),
            Value::Bool(false),
        ))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::Row;

    #[test]
    fn the_layout_rows_sit_together_without_a_header() {
        let page = page();
        let keys: Vec<&str> = page.rows().map(|row| row.key().as_str()).collect();
        assert_eq!(
            keys,
            [
                "sidebarPosition",
                "tabListScope",
                "sidebarFollowsFocus",
                "buildReadout",
            ]
        );
        let follows = page
            .rows()
            .find(|row| row.key().as_str() == "sidebarFollowsFocus");
        assert_eq!(
            follows.and_then(|row| row.default.clone()),
            Some(Value::Bool(true))
        );
        let list = page.rows().find(|row| row.key().as_str() == "tabListScope");
        let Some(Control::Select { width, .. }) = list.map(Row::control) else {
            panic!("the tab list is a select");
        };
        assert_eq!(*width, ControlWidth::Default, "its longest label fits");
        assert!(!layout().show_header);
        assert!(matches!(
            page.rows().next().map(Row::control),
            Some(Control::Segmented { .. })
        ));
    }
}
